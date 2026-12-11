.PHONY: up set-ip clear-parking-data

# Starts everything for development with the phone: sets the LAN IP, starts Docker, then the Expo dev server.
up: set-ip
	docker compose up --build -d
	cd apps/bank-mobile && npx expo start --offline --clear

set-ip:
	./scripts/set-lan-ip.sh

# Deletes parking user data (sessions, orders, payments, reminders, audit events, vehicles).
# Parking locations and rate bands are kept.
clear-parking-data:
	docker compose exec -T postgres sh -c 'psql -U "$$POSTGRES_USER" -d parking -v ON_ERROR_STOP=1 \
		-c "TRUNCATE expiry_reminders, parking_sessions, payment_attempts, parking_orders, audit_events, vehicles RESTART IDENTITY CASCADE;"'
