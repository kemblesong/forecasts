package service

import (
	"context"
	"errors"
	"math"
	"math/big"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/kemblesong/forecasts/internal/repository"
)

var (
	ErrInsufficientCredits = errors.New("insufficient credit balance")
	ErrQuestionNotOpen     = errors.New("question is not open for trading")
	ErrInvalidAmount       = errors.New("amount must be positive")
	ErrInvalidSide         = errors.New("side must be 'yes' or 'no'")
	ErrQuestionNotFound    = errors.New("question not found")
	ErrInsufficientShares  = errors.New("insufficient shares to sell")
)

type TradeService struct {
	pool    *pgxpool.Pool
	queries *repository.Queries
}

func NewTradeService(pool *pgxpool.Pool, q *repository.Queries) *TradeService {
	return &TradeService{
		pool:    pool,
		queries: q,
	}
}

// TradePreview contains calculated values for the trade preview UI
type TradePreview struct {
	Side            string
	CreditsToSpend  float64
	SharesReceived  float64
	CurrentPrice    float64 // Current price of the side being bought
	NewPrice        float64 // Price after trade executes
	PotentialPayout float64 // shares * 1 credit if correct
	UserBalance     int32
}

// TradeResult contains the result of an executed trade
type TradeResult struct {
	Trade        repository.Trade
	Position     repository.Position
	Question     repository.Question
	NewBalance   int32
	SharesBought float64
}

// SellPreview contains calculated values for the sell preview UI
type SellPreview struct {
	Side            string
	SharesToSell    float64
	CreditsReceived float64
	CurrentPrice    float64 // Current price of the side being sold
	NewPrice        float64 // Price after sell executes
	MaxShares       float64 // User's total shares of this side
}

// SellResult contains the result of an executed sell
type SellResult struct {
	Trade         repository.Trade
	Position      repository.Position
	Question      repository.Question
	NewBalance    int32
	SharesSold    float64
	CreditsGained float64
}

// CalculateCost computes credits needed to buy shares using LMSR
// cost = b * ln[e^((q_side + shares)/b) + e^(q_other/b)] - b * ln[e^(q_side/b) + e^(q_other/b)]
func (s *TradeService) CalculateCost(yesShares, noShares, b, shares float64, side string) float64 {
	var qSide, qOther float64
	if side == "yes" {
		qSide, qOther = yesShares, noShares
	} else {
		qSide, qOther = noShares, yesShares
	}

	// Before state
	before := b * math.Log(math.Exp(qSide/b)+math.Exp(qOther/b))

	// After state (adding shares to the side being bought)
	after := b * math.Log(math.Exp((qSide+shares)/b)+math.Exp(qOther/b))

	return after - before
}

// CalculateSharesForCredits inverts the cost function using binary search
func (s *TradeService) CalculateSharesForCredits(yesShares, noShares, b, credits float64, side string) float64 {
	const tolerance = 0.0001
	const maxIterations = 100

	// Upper bound: shares can't cost less than the minimum price per share
	// At worst, each share costs at least 0.01 credits (1% probability)
	low, high := 0.0, credits*100

	for i := 0; i < maxIterations; i++ {
		mid := (low + high) / 2
		cost := s.CalculateCost(yesShares, noShares, b, mid, side)

		if math.Abs(cost-credits) < tolerance {
			return mid
		}

		if cost < credits {
			low = mid
		} else {
			high = mid
		}
	}

	return (low + high) / 2
}

// GetTradePreview calculates preview data for a potential trade
func (s *TradeService) GetTradePreview(ctx context.Context, userID, questionID pgtype.UUID, credits float64, side string) (*TradePreview, error) {
	// Validate side
	if side != "yes" && side != "no" {
		return nil, ErrInvalidSide
	}

	// Validate amount
	if credits <= 0 {
		return nil, ErrInvalidAmount
	}

	// Get question
	question, err := s.queries.GetQuestionByID(ctx, questionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrQuestionNotFound
		}
		return nil, err
	}

	// Get user for balance
	user, err := s.queries.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	// Convert to float64 for calculations
	yesShares := numericToFloat64(question.YesShares)
	noShares := numericToFloat64(question.NoShares)
	b := numericToFloat64(question.LiquidityParam)

	// Calculate current price for the side being bought
	var currentPrice float64
	if side == "yes" {
		currentPrice = CalculateYesPrice(yesShares, noShares, b)
	} else {
		currentPrice = 1 - CalculateYesPrice(yesShares, noShares, b)
	}

	// Calculate shares received for credits
	sharesReceived := s.CalculateSharesForCredits(yesShares, noShares, b, credits, side)

	// Calculate new price after trade
	var newYesShares, newNoShares float64
	if side == "yes" {
		newYesShares = yesShares + sharesReceived
		newNoShares = noShares
	} else {
		newYesShares = yesShares
		newNoShares = noShares + sharesReceived
	}

	var newPrice float64
	if side == "yes" {
		newPrice = CalculateYesPrice(newYesShares, newNoShares, b)
	} else {
		newPrice = 1 - CalculateYesPrice(newYesShares, newNoShares, b)
	}

	return &TradePreview{
		Side:            side,
		CreditsToSpend:  credits,
		SharesReceived:  sharesReceived,
		CurrentPrice:    currentPrice,
		NewPrice:        newPrice,
		PotentialPayout: sharesReceived, // 1 credit per share if correct
		UserBalance:     user.CreditBalance,
	}, nil
}

// ExecuteTrade performs the trade in an atomic transaction
func (s *TradeService) ExecuteTrade(ctx context.Context, userID, questionID pgtype.UUID, credits float64, side string) (*TradeResult, error) {
	// Validate side
	if side != "yes" && side != "no" {
		return nil, ErrInvalidSide
	}

	// Validate amount
	if credits <= 0 {
		return nil, ErrInvalidAmount
	}

	var result TradeResult

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.queries.WithTx(tx)

		// 1. Get question and validate status
		question, err := qtx.GetQuestionByID(ctx, questionID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrQuestionNotFound
			}
			return err
		}

		if question.Status != "open" {
			return ErrQuestionNotOpen
		}

		// 2. Get user and validate balance
		user, err := qtx.GetUserByID(ctx, userID)
		if err != nil {
			return err
		}

		creditsInt := int32(math.Ceil(credits))
		if user.CreditBalance < creditsInt {
			return ErrInsufficientCredits
		}

		// 3. Calculate shares and prices
		yesShares := numericToFloat64(question.YesShares)
		noShares := numericToFloat64(question.NoShares)
		b := numericToFloat64(question.LiquidityParam)

		priceBefore := CalculateYesPrice(yesShares, noShares, b)
		sharesReceived := s.CalculateSharesForCredits(yesShares, noShares, b, credits, side)

		// Calculate new share totals
		var newYesShares, newNoShares float64
		if side == "yes" {
			newYesShares = yesShares + sharesReceived
			newNoShares = noShares
		} else {
			newYesShares = yesShares
			newNoShares = noShares + sharesReceived
		}

		priceAfter := CalculateYesPrice(newYesShares, newNoShares, b)

		// 4. Deduct credits from user (pass negative to subtract)
		updatedUser, err := qtx.UpdateUserCredits(ctx, repository.UpdateUserCreditsParams{
			ID:            userID,
			CreditBalance: -creditsInt,
		})
		if err != nil {
			return err
		}
		result.NewBalance = updatedUser.CreditBalance

		// 5. Update question shares
		updatedQuestion, err := qtx.UpdateQuestionShares(ctx, repository.UpdateQuestionSharesParams{
			ID:        questionID,
			YesShares: float64ToNumeric(newYesShares),
			NoShares:  float64ToNumeric(newNoShares),
		})
		if err != nil {
			return err
		}
		result.Question = updatedQuestion

		// 6. Upsert position (add shares to user's position)
		var yesSharesDelta, noSharesDelta pgtype.Numeric
		if side == "yes" {
			yesSharesDelta = float64ToNumeric(sharesReceived)
			noSharesDelta = float64ToNumeric(0)
		} else {
			yesSharesDelta = float64ToNumeric(0)
			noSharesDelta = float64ToNumeric(sharesReceived)
		}

		position, err := qtx.UpsertPosition(ctx, repository.UpsertPositionParams{
			UserID:     userID,
			QuestionID: questionID,
			YesShares:  yesSharesDelta,
			NoShares:   noSharesDelta,
			TotalCost:  float64ToNumeric(credits),
		})
		if err != nil {
			return err
		}
		result.Position = position

		// 7. Create trade record
		trade, err := qtx.CreateTrade(ctx, repository.CreateTradeParams{
			UserID:      userID,
			QuestionID:  questionID,
			Side:        side,
			Shares:      float64ToNumeric(sharesReceived),
			Cost:        float64ToNumeric(credits),
			PriceBefore: float64ToNumeric(priceBefore),
			PriceAfter:  float64ToNumeric(priceAfter),
		})
		if err != nil {
			return err
		}
		result.Trade = trade
		result.SharesBought = sharesReceived

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &result, nil
}

// float64ToNumeric converts a float64 to pgtype.Numeric
func float64ToNumeric(f float64) pgtype.Numeric {
	// Use big.Float for precise conversion
	bf := big.NewFloat(f)
	// Scale to 8 decimal places
	bf.Mul(bf, big.NewFloat(100000000))
	bi, _ := bf.Int(nil)

	return pgtype.Numeric{
		Int:   bi,
		Exp:   -8,
		Valid: true,
	}
}

// GetSellPreview calculates preview data for a potential sell
func (s *TradeService) GetSellPreview(ctx context.Context, userID, questionID pgtype.UUID, sharesToSell float64, side string) (*SellPreview, error) {
	// Validate side
	if side != "yes" && side != "no" {
		return nil, ErrInvalidSide
	}

	// Validate amount
	if sharesToSell <= 0 {
		return nil, ErrInvalidAmount
	}

	// Get question
	question, err := s.queries.GetQuestionByID(ctx, questionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrQuestionNotFound
		}
		return nil, err
	}

	// Get user's position
	position, err := s.queries.GetPosition(ctx, repository.GetPositionParams{
		UserID:     userID,
		QuestionID: questionID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrInsufficientShares
		}
		return nil, err
	}

	// Check user has enough shares
	var userShares float64
	if side == "yes" {
		userShares = numericToFloat64(position.YesShares)
	} else {
		userShares = numericToFloat64(position.NoShares)
	}

	if sharesToSell > userShares {
		return nil, ErrInsufficientShares
	}

	// Convert to float64 for calculations
	yesShares := numericToFloat64(question.YesShares)
	noShares := numericToFloat64(question.NoShares)
	b := numericToFloat64(question.LiquidityParam)

	// Calculate current price for the side being sold
	var currentPrice float64
	if side == "yes" {
		currentPrice = CalculateYesPrice(yesShares, noShares, b)
	} else {
		currentPrice = 1 - CalculateYesPrice(yesShares, noShares, b)
	}

	// Calculate credits received for selling shares
	// Selling is the reverse of buying - pass negative shares to get negative cost (our revenue)
	creditsReceived := -s.CalculateCost(yesShares, noShares, b, -sharesToSell, side)

	// Calculate new price after sell
	var newYesShares, newNoShares float64
	if side == "yes" {
		newYesShares = yesShares - sharesToSell
		newNoShares = noShares
	} else {
		newYesShares = yesShares
		newNoShares = noShares - sharesToSell
	}

	var newPrice float64
	if side == "yes" {
		newPrice = CalculateYesPrice(newYesShares, newNoShares, b)
	} else {
		newPrice = 1 - CalculateYesPrice(newYesShares, newNoShares, b)
	}

	return &SellPreview{
		Side:            side,
		SharesToSell:    sharesToSell,
		CreditsReceived: creditsReceived,
		CurrentPrice:    currentPrice,
		NewPrice:        newPrice,
		MaxShares:       userShares,
	}, nil
}

// ExecuteSell performs a sell in an atomic transaction
func (s *TradeService) ExecuteSell(ctx context.Context, userID, questionID pgtype.UUID, sharesToSell float64, side string) (*SellResult, error) {
	// Validate side
	if side != "yes" && side != "no" {
		return nil, ErrInvalidSide
	}

	// Validate amount
	if sharesToSell <= 0 {
		return nil, ErrInvalidAmount
	}

	var result SellResult

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.queries.WithTx(tx)

		// 1. Get question and validate status
		question, err := qtx.GetQuestionByID(ctx, questionID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrQuestionNotFound
			}
			return err
		}

		if question.Status != "open" {
			return ErrQuestionNotOpen
		}

		// 2. Get user's position and validate shares
		position, err := qtx.GetPosition(ctx, repository.GetPositionParams{
			UserID:     userID,
			QuestionID: questionID,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrInsufficientShares
			}
			return err
		}

		var userShares float64
		if side == "yes" {
			userShares = numericToFloat64(position.YesShares)
		} else {
			userShares = numericToFloat64(position.NoShares)
		}

		if sharesToSell > userShares {
			return ErrInsufficientShares
		}

		// 3. Calculate credits and prices
		yesShares := numericToFloat64(question.YesShares)
		noShares := numericToFloat64(question.NoShares)
		b := numericToFloat64(question.LiquidityParam)

		priceBefore := CalculateYesPrice(yesShares, noShares, b)

		// Revenue from selling = negative cost of buying negative shares
		creditsReceived := -s.CalculateCost(yesShares, noShares, b, -sharesToSell, side)

		// Calculate new share totals (subtract shares from pool)
		var newYesShares, newNoShares float64
		if side == "yes" {
			newYesShares = yesShares - sharesToSell
			newNoShares = noShares
		} else {
			newYesShares = yesShares
			newNoShares = noShares - sharesToSell
		}

		priceAfter := CalculateYesPrice(newYesShares, newNoShares, b)

		// 4. Add credits to user (positive value adds credits)
		creditsInt := int32(math.Floor(creditsReceived))
		updatedUser, err := qtx.UpdateUserCredits(ctx, repository.UpdateUserCreditsParams{
			ID:            userID,
			CreditBalance: creditsInt,
		})
		if err != nil {
			return err
		}
		result.NewBalance = updatedUser.CreditBalance

		// 5. Update question shares (reduce pool)
		updatedQuestion, err := qtx.UpdateQuestionShares(ctx, repository.UpdateQuestionSharesParams{
			ID:        questionID,
			YesShares: float64ToNumeric(newYesShares),
			NoShares:  float64ToNumeric(newNoShares),
		})
		if err != nil {
			return err
		}
		result.Question = updatedQuestion

		// 6. Update position (subtract shares using negative values in upsert)
		var yesSharesDelta, noSharesDelta pgtype.Numeric
		if side == "yes" {
			yesSharesDelta = float64ToNumeric(-sharesToSell)
			noSharesDelta = float64ToNumeric(0)
		} else {
			yesSharesDelta = float64ToNumeric(0)
			noSharesDelta = float64ToNumeric(-sharesToSell)
		}

		// Use negative cost to reduce total_cost
		positionResult, err := qtx.UpsertPosition(ctx, repository.UpsertPositionParams{
			UserID:     userID,
			QuestionID: questionID,
			YesShares:  yesSharesDelta,
			NoShares:   noSharesDelta,
			TotalCost:  float64ToNumeric(-creditsReceived),
		})
		if err != nil {
			return err
		}
		result.Position = positionResult

		// 7. Create trade record with NEGATIVE shares and cost
		trade, err := qtx.CreateTrade(ctx, repository.CreateTradeParams{
			UserID:      userID,
			QuestionID:  questionID,
			Side:        side,
			Shares:      float64ToNumeric(-sharesToSell),
			Cost:        float64ToNumeric(-creditsReceived),
			PriceBefore: float64ToNumeric(priceBefore),
			PriceAfter:  float64ToNumeric(priceAfter),
		})
		if err != nil {
			return err
		}
		result.Trade = trade
		result.SharesSold = sharesToSell
		result.CreditsGained = creditsReceived

		return nil
	})

	if err != nil {
		return nil, err
	}

	return &result, nil
}
