docker network create dbnet
docker volume create adminer-pgdata
docker run -d --name db --network dbnet -e POSTGRES_USER=admin -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=eventsdb -v adminer-pgdata:/var/lib/postgresql/data postgres:16
docker run -d --name adminer --network dbnet -p 8081:8080 -e ADMINER_DEFAULT_SERVER=db adminer
docker ps --filter network=dbnet
docker network inspect dbnet --format '{{range .Containers}}{{.Name}} {{.IPv4Address}}{{"\n"}}{{end}}'
curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8081
docker exec adminer php -r 'echo gethostbyname("db"), PHP_EOL;'
docker exec -it db psql -U admin -d eventsdb -c "CREATE TABLE events (id serial PRIMARY KEY, title text, tickets_left int);"
docker exec -it db psql -U admin -d eventsdb -c "INSERT INTO events (title, tickets_left) VALUES ('Концерт', 100);"
docker rm -f adminer db
docker network rm dbnet
