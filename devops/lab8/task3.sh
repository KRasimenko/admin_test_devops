docker volume create pgdata16
docker run -d --name pg16 -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=eventsdb -v pgdata16:/var/lib/postgresql/data postgres:16
docker exec -it pg16 psql -U postgres -d eventsdb -c "CREATE TABLE events (id serial PRIMARY KEY, title text NOT NULL, tickets_left int NOT NULL);"
docker exec -it pg16 psql -U postgres -d eventsdb -c "INSERT INTO events (title, tickets_left) VALUES ('Концерт', 100), ('Фестиваль', 250);"
docker rm -f pg16
docker run -d --name pg16-new -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=eventsdb -v pgdata16:/var/lib/postgresql/data postgres:16
docker exec -it pg16-new psql -U postgres -d eventsdb -c "SELECT * FROM events;"
docker rm -f pg16-new
