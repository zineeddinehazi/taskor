include .env

# Create new migration
create_migration:
	@read -p "Enter migration name: " name; \
	migrate create -ext sql -dir migrations -seq $$name

# Check migration version
migrate_version:
	migrate -path migrations -database "$(DATABASE_URL)" version

# Run all pending migrations
migrate_up:
	migrate -path migrations -database "$(DATABASE_URL)" -verbose up

# Rollback last migration
migrate_down:
	migrate -path migrations -database "$(DATABASE_URL)" -verbose down 1

# Rollback all migrations
migrate_down_all:
	migrate -path migrations -database "$(DATABASE_URL)" -verbose down -all

# Force migration to specific version (use carefully!)
migrate_force:
	@read -p "Enter version: " version; \
	migrate -path migrations -database "$(DATABASE_URL)" force $$version

.PHONY: create_migration migrate_version migrate_up migrate_down migrate_down_all migrate_force
