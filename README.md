# Network Test Project

3-tier app to test the Docker plugin's network tab.

```
browser → gateway:8080 → api:3000 → redis:6379
```

- **gateway** — Go HTTP server, proxies requests to api
- **api** — Node.js, reads/writes a redis counter
- **redis** — stores the hit counter

## Build the images

```bash
cd gateway && docker build -t network-test-gateway .
cd api     && docker build -t network-test-api .
```

## Test via the dashboard (manual steps)

### 1. Create the network
Networks tab → Create network → name: `app-net`, driver: `bridge`

### 2. Run redis
Run container → image: `redis:alpine`, name: `redis`, network: `app-net`

### 3. Run the api
Run container → image: `network-test-api`, name: `api`, network: `app-net`

### 4. Run gateway
Run container → image: `network-test-gateway`, name: `gateway`, network: `app-net`, port: `8080:8080`

### 5. Verify connectivity

```bash
# gateway root
curl http://localhost:8080/

# api health (via gateway proxy)
curl http://localhost:8080/health

# increment redis counter (tests api → redis link)
curl http://localhost:8080/hit

# read counter back
curl http://localhost:8080/hits
```

### 6. What to check in the Networks tab
- `app-net` should show all 3 containers: `gateway`, `api`, `redis`
- Disconnect `api` from `app-net` → `curl http://localhost:8080/hit` should return 502
- Reconnect `api` → should work again
- Disconnect `redis` → api returns 500 (can't reach redis)
- Reconnect `redis` → counter resumes from where it left off

## Teardown

```bash
docker rm -f gateway api redis
docker network rm app-net
docker rmi network-test-gateway network-test-api
```
