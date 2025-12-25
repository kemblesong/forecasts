# ADR-004: Use LMSR for Automated Market Making

## Status

Accepted

## Context

Prediction markets need a mechanism to determine prices and execute trades. For an internal team prediction market, order books don't work well because:

- User base is small
- Trading volume is sporadic
- We can't rely on finding matching counterparties

Options considered:
1. Order book (limit orders matching buyers/sellers)
2. Continuous Double Auction
3. LMSR (Logarithmic Market Scoring Rule)
4. CPMM (Constant Product Market Maker)

## Decision

We chose **LMSR (Logarithmic Market Scoring Rule)** as our automated market maker.

Formula: `P(yes) = e^(q_yes / b) / [e^(q_yes / b) + e^(q_no / b)]`

We set `b=100` for MVP, providing reasonable liquidity while bounding platform exposure.

## Consequences

### Positive

- **Instant liquidity**: Users can always trade at algorithmically determined prices
- **No counterparty needed**: Platform acts as market maker
- **Bounded loss**: Maximum platform loss is predictable per market
- **Proven**: Used by Polymarket, Metaculus, and others

### Negative

- Platform subsidizes liquidity
- Fixed `b` parameter may not suit all questions
- More complex than simple betting pools

See `prd/internal-prediction-market.md` for full formulas.
