cd event-service
mv .dockerignore /tmp/.dockerignore.bak
docker build -t event-service:no-ignore .
mv /tmp/.dockerignore.bak .dockerignore
docker build -t event-service:v1 .
docker images event-service

docker run -d --name event-svc -p 8082:8080 -p 9092:9090 event-service:v1
curl -X POST http://localhost:8082/events -H "Content-Type: application/json" -d '{"title":"Концерт","venue":"Ставрополь","event_date":1798000000,"ticket_price":2500,"tickets_left":2}'
curl http://localhost:8082/events/<id>
curl -X POST http://localhost:8082/events/<id>/buy
curl http://localhost:8082/events/unknown
grpcurl -plaintext localhost:9092 list
docker logs event-svc
docker rm -f event-svc
