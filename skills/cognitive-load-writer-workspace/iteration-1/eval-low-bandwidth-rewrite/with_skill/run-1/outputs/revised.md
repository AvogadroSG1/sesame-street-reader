# Database Failover Incident Review

## Summary and Impact

A database failover interrupted order processing on the evening of the 14th.

- The primary lost its network connection for about four minutes.
- Automated failover promoted a replica that was roughly 90 seconds behind the primary.
- Order writes acknowledged during that 90-second window were lost.
- The support team spent the next two days reconciling about 300 orders by hand.

## Timeline

- **18:02:** The monitoring system flagged rising connection errors from the order service.
- **18:04:** The cluster manager decided the primary was unhealthy and started the failover.
- **18:05:** The new primary accepted writes.
- **After 18:05:** The order service kept connections open to the old primary for several more minutes. Its connection pool checked health only when a request failed. Those failed requests returned database outage errors.

## Root Causes

The failover itself worked as designed. Two problems caused the outage and data loss.

### 1. Asynchronous replication and silenced lag alert

- We had configured asynchronous replication to protect write latency.
- We never wrote down how much data loss the business would accept in exchange.
- Nobody on the current team made that trade-off consciously.
- The team silenced the replication lag alert two years earlier. It had fired so often that people stopped reading it.

### 2. Stale connection pool sessions

- The connection pool reused sessions opened against the old primary.
- Some reused sessions kept returning reads from the old primary until they timed out.
- Customers who refreshed their order history during that window saw orders that had already been cancelled.
- We shipped a fix the following week. The fix shortened the connection lifetime and added a health check on every checkout.

## Follow-Up Plan

Each follow-up item has a named owner and a due date.

1. Agree with finance on how much data loss is acceptable for orders. Set replication to match that limit.
2. Restore the replication lag alert. Page someone only when lag would exceed the agreed limit.
3. Rehearse the failover every quarter in staging. Make the next failover an exercise, not a surprise.

We will report progress at the next operations review. We will close this review only when all three items are verified in production.
