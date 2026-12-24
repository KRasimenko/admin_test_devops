docker version
docker info
docker run hello-world

docker pull nginx
docker pull nginx:1.25-alpine
docker images
docker inspect nginx:latest
docker rmi nginx:1.25-alpine
docker run -d --name test-nginx nginx
docker rmi nginx
docker rm -f test-nginx

docker run -d --name my-nginx nginx
docker ps
docker ps -a
docker logs my-nginx
docker stop my-nginx
docker start my-nginx
docker restart my-nginx
docker rm -f my-nginx

docker run -d --name web -p 8080:80 nginx
docker port web
curl http://localhost:8080

docker exec web ls /etc/nginx/
docker exec web hostname
docker exec web bash -c "echo 'test' > /tmp/check.txt"
docker exec web cat /tmp/check.txt

mkdir -p ~/nginx-html
echo "<h1>Hello from host</h1>" > ~/nginx-html/index.html
docker run -d --name web-bind -p 8081:80 -v ~/nginx-html:/usr/share/nginx/html:ro nginx
curl http://localhost:8081
echo "<h1>Hello from host, updated</h1>" > ~/nginx-html/index.html
curl http://localhost:8081

docker volume create pgdata
docker run -d --name pg -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=mydb -v pgdata:/var/lib/postgresql/data -p 5432:5432 postgres:16
docker exec -it pg psql -U postgres -d mydb -c "CREATE TABLE test (id int);"
docker rm -f pg
docker run -d --name pg2 -e POSTGRES_PASSWORD=secret -e POSTGRES_DB=mydb -v pgdata:/var/lib/postgresql/data -p 5432:5432 postgres:16
docker exec -it pg2 psql -U postgres -d mydb -c "\dt"
docker volume ls
docker volume inspect pgdata

docker network create mynet
docker run -d --name nginx1 --network mynet nginx
docker run --rm --network mynet alpine sh -c "apk add --no-cache curl >/dev/null && curl -s http://nginx1 | head -n 4"
docker network inspect mynet

docker system df
docker rm -f web web-bind pg2 nginx1
docker container prune -f
docker image prune -a -f
docker volume prune -f
docker system df
