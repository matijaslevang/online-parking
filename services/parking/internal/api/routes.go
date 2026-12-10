package api

import (
	"net/http"

	"gorm.io/gorm"

	"parking/internal/auth"
	"parking/internal/psp"
)

func NewRouter(db *gorm.DB, authenticator *auth.Authenticator, geocoder SegmentGeocoder, pspClient *psp.Client, pspCallbackSecret string) http.Handler {
	mux := http.NewServeMux()

	healthHandler := HealthHandler{DB: db}
	mux.HandleFunc("GET /api/health", healthHandler.Check)

	currentUserHandler := auth.RequireAnyRole(http.HandlerFunc(GetCurrentUser), "user")
	mux.Handle("GET /api/me", authenticator.RequireUser(currentUserHandler))

	locationHandler := ParkingLocationHandler{DB: db}
	listLocationsHandler := auth.RequireAnyRole(http.HandlerFunc(locationHandler.List), "user")
	getLocationHandler := auth.RequireAnyRole(http.HandlerFunc(locationHandler.Get), "user")
	mux.Handle("GET /api/parking-locations", authenticator.RequireUser(listLocationsHandler))
	mux.Handle("GET /api/parking-locations/{id}", authenticator.RequireUser(getLocationHandler))

	mapSegmentHandler := MapSegmentHandler{DB: db, Geocoder: geocoder}
	getMapSegmentHandler := auth.RequireAnyRole(http.HandlerFunc(mapSegmentHandler.Get), "user")
	mux.Handle("GET /api/parking-locations/{id}/map-segment", authenticator.RequireUser(getMapSegmentHandler))

	vehicleHandler := VehicleHandler{DB: db}
	listVehiclesHandler := auth.RequireAnyRole(http.HandlerFunc(vehicleHandler.List), "user")
	createVehicleHandler := auth.RequireAnyRole(http.HandlerFunc(vehicleHandler.Create), "user")
	updateVehicleHandler := auth.RequireAnyRole(http.HandlerFunc(vehicleHandler.Update), "user")
	deleteVehicleHandler := auth.RequireAnyRole(http.HandlerFunc(vehicleHandler.Delete), "user")
	mux.Handle("GET /api/vehicles", authenticator.RequireUser(listVehiclesHandler))
	mux.Handle("POST /api/vehicles", authenticator.RequireUser(createVehicleHandler))
	mux.Handle("PATCH /api/vehicles/{id}", authenticator.RequireUser(updateVehicleHandler))
	mux.Handle("DELETE /api/vehicles/{id}", authenticator.RequireUser(deleteVehicleHandler))

	orderHandler := OrderHandler{DB: db}
	createOrderHandler := auth.RequireAnyRole(http.HandlerFunc(orderHandler.Create), "user")
	mux.Handle("POST /api/orders", authenticator.RequireUser(createOrderHandler))

	paymentHandler := PaymentHandler{DB: db, PSP: pspClient}
	startPaymentHandler := auth.RequireAnyRole(http.HandlerFunc(paymentHandler.Start), "user")
	mux.Handle("POST /api/orders/{id}/payment", authenticator.RequireUser(startPaymentHandler))

	pspCallbackHandler := PspCallbackHandler{DB: db, CallbackSecret: pspCallbackSecret}
	mux.HandleFunc("POST /api/psp/callback", pspCallbackHandler.Receive)

	sessionHandler := SessionHandler{DB: db}
	listActiveSessionsHandler := auth.RequireAnyRole(http.HandlerFunc(sessionHandler.ListActive), "user")
	createExtensionHandler := auth.RequireAnyRole(http.HandlerFunc(sessionHandler.CreateExtension), "user")
	listHistoryHandler := auth.RequireAnyRole(http.HandlerFunc(sessionHandler.ListHistory), "user")
	mux.Handle("GET /api/sessions", authenticator.RequireUser(listActiveSessionsHandler))
	mux.Handle("POST /api/sessions/{id}/extensions", authenticator.RequireUser(createExtensionHandler))
	mux.Handle("GET /api/history", authenticator.RequireUser(listHistoryHandler))

	return mux
}
