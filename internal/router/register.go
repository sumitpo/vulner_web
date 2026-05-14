package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog/hlog"

	"hospital/internal/handlers"
	"hospital/internal/logging"
	"hospital/internal/models"
)

func applyMiddleware(r chi.Router) {
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(hlog.NewHandler(logging.L))
	r.Use(hlog.URLHandler("url"))
	r.Use(hlog.MethodHandler("method"))
	r.Use(hlog.RemoteAddrHandler("ip"))
	r.Use(recoverer)
}

func registerPublicRoutes(r chi.Router, h *handlers.Server) {
	r.Get("/", h.Home)
	r.Method(http.MethodGet, "/login", http.HandlerFunc(h.Login))
	r.Method(http.MethodPost, "/login", http.HandlerFunc(h.Login))
	r.Post("/logout", h.Logout)
}

func registerReadAPIRoutes(r chi.Router, h *handlers.Server) {
	r.Get("/api/v1/health", h.APIHealth)
	r.Get("/api/v1/departments", h.APIDepartments)
	r.Get("/api/v1/doctors", h.APIDoctorsPublic)
	r.Get("/api/v1/nurses", h.APINursesPublic)
}

func registerSeedRoutes(r chi.Router, h *handlers.Server) {
	r.Route("/api/v1/seed", func(sr chi.Router) {
		sr.Use(h.RequireSeed)
		sr.Post("/department", h.SeedDepartment)
		sr.Post("/user", h.SeedUser)
		sr.Post("/doctor", h.SeedDoctor)
		sr.Post("/nurse", h.SeedNurse)
		sr.Post("/patient", h.SeedPatientProfile)
		sr.Post("/appointment", h.SeedAppointment)
		sr.Post("/visit", h.SeedVisit)
		sr.Post("/reset", h.SeedReset)
	})
}

func registerAppRoutes(r chi.Router, h *handlers.Server) {
	r.Route("/app", func(ar chi.Router) {
		ar.Use(h.RequireAuth)
		ar.Get("/", h.AppRoot)
		ar.With(h.RequireRole(models.RoleAdmin)).Get("/admin", h.AdminHome)
		ar.With(h.RequireRole(models.RoleAdmin)).Post("/admin/department", h.AdminAddDepartment)
		ar.With(h.RequireRole(models.RoleAdmin)).Post("/admin/staff", h.AdminAddStaff)
		ar.With(h.RequireRole(models.RoleDoctor)).Get("/doctor", h.DoctorHome)
		ar.With(h.RequireRole(models.RoleDoctor)).Post("/doctor/visit", h.DoctorCreateVisit)
		ar.With(h.RequireRole(models.RoleDoctor)).Post("/doctor/record", h.DoctorAddRecord)
		ar.With(h.RequireRole(models.RoleNurse)).Get("/nurse", h.NurseHome)
		ar.With(h.RequireRole(models.RoleNurse)).Post("/nurse/record", h.NurseAddRecord)
		ar.With(h.RequireRole(models.RolePatient)).Get("/patient", h.PatientHome)
		ar.With(h.RequireRole(models.RolePatient)).Post("/patient/book", h.PatientBook)
		ar.With(h.RequireRole(models.RolePatient)).Post("/patient/pay", h.PatientPay)
	})
}
