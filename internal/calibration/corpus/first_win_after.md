The load balancer checks the `/healthz` path every thirty seconds. A node that returns three HTTP 503 replies in a row leaves the active pool right away.

In-flight requests still keep a fifteen-second drain window so active work finishes cleanly. At the same time, the monitor posts an incident alert to the operations channel. On-call engineers then check what ran out of resources before they restart the affected container.
