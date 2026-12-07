set dotenv-load

default:
    @just --list

migrate-up:
    migrate -path migrations -database "$DATABASE_URL" up

migrate-down n="1":
    migrate -path migrations -database "$DATABASE_URL" down {{ n }}

migrate-force n:
    migrate -path migrations -database "$DATABASE_URL" force {{ n }}

migrate-create name:
    migrate create -ext sql -dir migrations -seq {{ name }}
