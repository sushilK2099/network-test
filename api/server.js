const http = require('http');
const redis = require('redis');

const client = redis.createClient({ url: 'redis://redis:6379' });
client.connect().catch(console.error);

const server = http.createServer(async (req, res) => {
  res.setHeader('Content-Type', 'application/json');

  if (req.url === '/health') {
    res.end(JSON.stringify({ status: 'ok', service: 'api' }));
    return;
  }

  if (req.url === '/hit') {
    try {
      const count = await client.incr('hits');
      res.end(JSON.stringify({ hits: count, message: 'incremented hit counter in redis' }));
    } catch (e) {
      res.statusCode = 500;
      res.end(JSON.stringify({ error: e.message }));
    }
    return;
  }

  if (req.url === '/hits') {
    try {
      const count = await client.get('hits');
      res.end(JSON.stringify({ hits: parseInt(count) || 0 }));
    } catch (e) {
      res.statusCode = 500;
      res.end(JSON.stringify({ error: e.message }));
    }
    return;
  }

  res.statusCode = 404;
  res.end(JSON.stringify({ error: 'not found' }));
});

server.listen(3000, () => console.log('API listening on :3000'));
