docker login
docker tag event-service:v1 triddov/event-service:v1
docker push triddov/event-service:v1
docker rmi triddov/event-service:v1 event-service:v1
docker pull triddov/event-service:v1
docker run --rm -p 8082:8080 triddov/event-service:v1
