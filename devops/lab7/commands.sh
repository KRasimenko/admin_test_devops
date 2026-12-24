cd event-service
git init
git add .
git commit -m "Initial commit"
git branch -M main
git remote add origin https://github.com/triddov/event-service.git
git push -u origin main

mkdir -p .github/workflows
touch .github/workflows/ci.yml .github/workflows/docker.yml
git add .github/workflows/ci.yml .github/workflows/docker.yml Dockerfile .golangci.yml README.md
git commit -m "Add CI/CD pipelines"
git push

git checkout -b feature/lint-check
git commit -am "Add unused function to check linter"
git push -u origin feature/lint-check
gh pr create --base main --head feature/lint-check --title "Lint check" --body "Intentional linter error"
git commit -am "Remove unused function"
git push

docker pull triddov/event-service:main
docker run --rm -d --name event-svc -p 8080:8080 -p 9090:9090 triddov/event-service:main
curl -X POST http://localhost:8080/events -H "Content-Type: application/json" -d '{"title":"Концерт","venue":"Ставрополь","event_date":1798000000,"ticket_price":2500,"tickets_left":10}'
curl http://localhost:8080/events/<id>
docker stop event-svc

gh run download --name coverage-go1.22
go tool cover -func=coverage.out
go tool cover -html=coverage.out
