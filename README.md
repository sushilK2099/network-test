# Network Test Project

3-tier app to test the Docker plugin's network tab.

```
browser → nginx:80 → api:3000 → redis:6379
```

## Build the images

```bash
cd api   && docker build -t network-test-api .
cd nginx && docker build -t network-test-nginx .
```

## Test via the dashboard (manual steps)

### 1. Create the network
Networks tab → Create network → name: `app-net`, driver: `bridge`

### 2. Run redis
Run container → image: `redis:alpine`, name: `redis`, network: `app-net`

### 3. Run the api
Run container → image: `network-test-api`, name: `api`, network: `app-net`

### 4. Run nginx
Run container → image: `network-test-nginx`, name: `nginx`, network: `app-net`, port: `8080:80`

### 5. Verify connectivity
```bash
# nginx root
curl http://localhost:8080/

# api health (via nginx proxy)
curl http://localhost:8080/api/health

# increment redis counter (tests api → redis link)
curl http://localhost:8080/api/hit

# read counter back
curl http://localhost:8080/api/hits
```

### 6. What to check in the Networks tab
- `app-net` should show all 3 containers: `nginx`, `api`, `redis`
- Disconnect `api` from `app-net` → `curl http://localhost:8080/api/hit` should fail with 502
- Reconnect `api` → should work again
- Disconnect `redis` → api returns 500 (can't reach redis)
- Reconnect `redis` → counter resumes from where it left off

## Teardown
```bash
docker rm -f nginx api redis
docker network rm app-net
docker rmi network-test-api network-test-nginx
```
