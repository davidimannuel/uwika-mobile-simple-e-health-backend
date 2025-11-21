# https://github.com/golang-migrate/migrate
# make create-db-migration name=<migration_name>, example: make create-db-migration name=create_users_table
create-db-migration:
	migrate create -ext sql -dir dbscript/migrations $(name)

migrate-up:
	migrate -source file://dbscript/migrations -database postgres://postgres:s3cret@127.0.0.1:5432/e_health?sslmode=disable up

migrate-down:
	migrate -source file://dbscript/migrations -database postgres://postgres:s3cret@127.0.0.1:5432/e_health?sslmode=disable down -all

run-all:
	docker-compose up -d

stop-all:
	docker-compose down

restart-all:
	docker-compose down
	docker-compose up --build -d

run-all-build:
	docker-compose up --build -d

ngrok:
	ngrok http 8080