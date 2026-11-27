# Database Failover Incident Review

## Summary

A database failover interrupted order processing on the evening of the 14th. The primary node lost its network connection for about four minutes. Automated failover promoted a replica that was roughly 90 seconds behind the primary.

Order writes acknowledged in that 90-second window were lost. The support team spent the next two days reconciling about 300 orders by hand.

## Timeline

- **18:02:** The monitoring system flagged rising connection errors from the order service.
- **18:04:** The cluster manager decided the primary node was unhealthy and started failover.
- **18:05:** The new primary node accepted writes.
- **After 18:05:** For several more minutes, the order service kept connections open to the old primary node. Its connection pool checked health only when a request failed. Those requests returned errors that looked like a database outage. That is what they were.

## Root Causes

### 1. Asynchronous Replication Without a Data-Loss Limit

The failover itself worked as designed. We had configured asynchronous replication to protect write latency. We never wrote down how much data loss the business would accept in exchange.

Nobody on the current team made that trade-off consciously. The replication lag alert had been silenced two years earlier. It fired so often that people stopped reading it.

### 2. Stale Connections in the Connection Pool

The connection pool reused sessions opened against the old primary node. Some sessions kept returning reads from that stale node until they timed out. Customers who refreshed their order history during that window saw cancelled orders.

## Fix Already Shipped

The following week, we shipped two fixes to the connection pool. We set a shorter connection lifetime, and we added a health check on every checkout.

## Follow-Up Plan

Each follow-up item has a named owner and a due date:

1. **Set a data-loss limit.** Agree with finance on how much data loss is acceptable for orders. Set replication to match that limit.
2. **Restore the lag alert.** Set the lag alert threshold to page someone only when lag would exceed that limit.
3. **Rehearse failover quarterly.** Rehearse failover every quarter in staging. The next failover should be an exercise, not a surprise.

We will report progress at the next operations review. We will close this review only when all three items are verified in production.
