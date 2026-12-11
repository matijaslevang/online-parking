.PHONY: up set-ip

# Starts everything for development with the phone: sets the LAN IP, starts Docker, then the Expo dev server.
up: set-ip
	docker compose up --build -d
	cd apps/bank-mobile && npx expo start --offline --clear

set-ip:
	./scripts/set-lan-ip.sh
