docker network create appnet
docker run -d --name db --network appnet -e POSTGRES_PASSWORD=secret postgres:16
docker run -d --name api --network appnet -p 8080:8080 event-service:v1
docker exec api ping -c 3 db
docker exec api nslookup db
docker network inspect appnet
docker rm -f api db
docker network rm appnet
