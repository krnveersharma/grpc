# How would you design and scale the system to meet this requirement? Consider horizontal scaling, gRPC load balancing, report storage persistence, and reliability. You can assume you can change the code, infra, and deployment strategy.

## 1. Horizontal Scaling & Load Balancing
- Use nginx as a reverse proxy and load balancer.  Monitor server load and distribute incoming requests to the server with the least number of active requests.

## 2. Report Storage & Persistence
- For report storage persistence, in every server when saving the report, we will push it to kafka and another worker will get requests and upload it to s3.

## 3. Reliability & Fault Tolerance
  1. Upon receiving a request, mark it as Pending and return this state to the client immediately.
  2. Push the request metadata to Kafka for background processing.
  3. Update request status to Processing when a server picks it up.
  4. On successful completion, mark as Completed and notify the client via **Server-Sent Events (SSE) or WebSocket.
- **Retry Mechanism:**
  - If a server fails during processing:
    - Check the last updated timestamp of the request.
    - If older than a threshold (e.g., 2 minutes), another server picks up the request from the Kafka queue.  

