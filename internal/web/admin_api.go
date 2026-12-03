package web

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/chichorivera/autto/internal/auth"
	"github.com/chichorivera/autto/internal/catalog"
	"github.com/chichorivera/autto/internal/demo"
	"github.com/chichorivera/autto/internal/media"
	"github.com/chichorivera/autto/internal/settings"
)

// mountAdminAPI registra /api/admin/*. Convención: JSON en ambos sentidos,
// errores como {"error": "...", "fields": {...}} y códigos HTTP estándar.
func (s *Server) mountAdminAPI(r chi.Router) {
	r.Post("/session", s.login)
	r.Delete("/session", s.logout)

	r.Group(func(r chi.Router) {
		r.Use(s.requireUser(""))
		r.Get("/me", s.me)
		r.Get("/stats", s.stats)
		r.Get("/options", s.options)

		r.Get("/vehicles", s.listVehicles)
		r.Post("/vehicles", s.createVehicle)
		r.Get("/vehicles/{id}", s.getVehicle)
		r.Put("/vehicles/{id}", s.updateVehicle)
		r.Delete("/vehicles/{id}", s.deleteVehicle)
		r.Post("/vehicles/{id}/duplicate", s.duplicateVehicle)
		r.Post("/vehicles/{id}/photos", s.uploadPhotos)
		r.Put("/vehicles/{id}/photos/order", s.reorderPhotos)
		r.Patch("/vehicles/{id}/photos/{photoID}", s.updatePhoto)
		r.Delete("/vehicles/{id}/photos/{photoID}", s.deletePhoto)

		r.Get("/brands", s.listBrands)
		r.Get("/brands/{id}/models", s.listModels)
		r.Post("/brands/{id}/models", s.createModel)

		r.Group(func(r chi.Router) {
			r.Use(s.requireUser(auth.RoleAdmin))
			r.Post("/brands", s.createBrand)
			r.Get("/settings", s.getSettings)
			r.Put("/settings", s.saveSettings)
			r.Get("/users", s.listUsers)
			r.Post("/users", s.createUser)
		})
	})
}

// ---------------------------------------------------------------------------
// Sesión

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	if !s.loginLimiter.Allow(clientIP(r)) {
		writeError(w, http.StatusTooManyRequests, "Demasiados intentos. Espera un minuto y vuelve a intentar")
		return
	}
	var in loginInput
	if !decodeJSON(w, r, &in) {
		return
	}
	token, user, err := s.Auth.Login(r.Context(), in.Email, in.Password)
	if errors.Is(err, auth.ErrInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}
	if err != nil {
		writeErr(w, r, err)
		return
	}
	s.setSessionCookie(w, token)
	writeJSON(w, http.StatusOK, user)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := s.Auth.Logout(r.Context(), c.Value); err != nil {
			slog.WarnContext(r.Context(), "cerrar sesión", "err", err)
		}
	}
	s.clearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	u, _ := currentUser(r.Context())
	site, err := s.Settings.Site(r.Context())
	if err != nil {
		writeErr(w, r, err)
		return
	}
	out := map[string]any{
		"user":    u,
		"site":    map[string]string{"name": site.Name, "brandColor": site.BrandColor, "url": s.base(r)},
		"version": s.Version,
	}
	if s.Demo != nil {
		out["demo"] = map[string]any{"nextReset": s.Demo.NextReset()}
	}
	writeJSON(w, http.StatusOK, out)
}

// removePhoto borra los archivos de una foto. Las fotos del paquete de demo
// las comparten todos los reinicios, así que nunca se borran.
func (s *Server) removePhoto(ctx context.Context, key string) {
	if demo.IsPackPhoto(key) {
		return
	}
	if err := s.Media.Remove(ctx, key); err != nil {
		slog.WarnContext(ctx, "borrar archivos de foto", "key", key, "err", err)
	}
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	counts, err := s.Catalog.StatusCounts(r.Context())
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"byStatus": counts})
}

func (s *Server) options(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"statuses":          catalog.Statuses,
		"fuels":             catalog.Fuels,
		"transmissions":     catalog.Transmissions,
		"bodies":            catalog.Bodies,
		"drivetrains":       catalog.Drivetrains,
		"plateVisibilities": catalog.PlateVisibilites,
		"photoWidths":       media.Widths,
	})
}

// ---------------------------------------------------------------------------
// Vehículos

// vehicleInput son los campos editables desde el panel.
type vehicleInput struct {
	BrandID         int64    `json:"brandId"`
	ModelID         int64    `json:"modelId"`
	Version         string   `json:"version"`
	Year            int      `json:"year"`
	Km              int      `json:"km"`
	Price           int64    `json:"price"`
	PriceUF         *float64 `json:"priceUf"`
	Fuel            string   `json:"fuel"`
	Transmission    string   `json:"transmission"`
	Body            string   `json:"body"`
	Drivetrain      string   `json:"drivetrain"`
	Color           string   `json:"color"`
	Doors           int      `json:"doors"`
	EngineCC        int      `json:"engineCc"`
	Plate           string   `json:"plate"`
	PlateVisibility string   `json:"plateVisibility"`
	Description     string   `json:"description"`
	Equipment       []string `json:"equipment"`
	Status          string   `json:"status"`
	Featured        bool     `json:"featured"`
}

func (in vehicleInput) apply(v *catalog.Vehicle) {
	v.BrandID, v.ModelID, v.Version, v.Year, v.Km = in.BrandID, in.ModelID, in.Version, in.Year, in.Km
	v.Price, v.PriceUF, v.Fuel, v.Transmission = in.Price, in.PriceUF, in.Fuel, in.Transmission
	v.Body, v.Drivetrain, v.Color, v.Doors, v.EngineCC = in.Body, in.Drivetrain, in.Color, in.Doors, in.EngineCC
	v.Plate, v.PlateVisibility, v.Description = in.Plate, in.PlateVisibility, in.Description
	v.Equipment, v.Status, v.Featured = append([]string{}, in.Equipment...), catalog.Status(in.Status), in.Featured
}

func (s *Server) listVehicles(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := catalog.ParseFilter(q)
	f.PerPage = 50
	f.Statuses = []catalog.Status{catalog.StatusDraft, catalog.StatusAvailable, catalog.StatusReserved, catalog.StatusSold}
	if st := q.Get("estado"); st != "" {
		f.Statuses = []catalog.Status{catalog.Status(st)}
	}
	page, err := s.Catalog.Search(r.Context(), f)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *Server) getVehicle(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "id")
	if !ok {
		return
	}
	v, err := s.Catalog.Get(r.Context(), id)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) createVehicle(w http.ResponseWriter, r *http.Request) {
	var in vehicleInput
	if !decodeJSON(w, r, &in) {
		return
	}
	var v catalog.Vehicle
	in.apply(&v)
	if err := s.Catalog.Create(r.Context(), &v); err != nil {
		writeErr(w, r, err)
		return
	}
	created, err := s.Catalog.Get(r.Context(), v.ID)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) updateVehicle(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "id")
	if !ok {
		return
	}
	var in vehicleInput
	if !decodeJSON(w, r, &in) {
		return
	}
	v := catalog.Vehicle{ID: id}
	in.apply(&v)
	if err := s.Catalog.Update(r.Context(), &v); err != nil {
		writeErr(w, r, err)
		return
	}
	updated, err := s.Catalog.Get(r.Context(), id)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) deleteVehicle(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "id")
	if !ok {
		return
	}
	photos, err := s.Catalog.Delete(r.Context(), id)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	for _, p := range photos {
		s.removePhoto(r.Context(), p.Key)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) duplicateVehicle(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "id")
	if !ok {
		return
	}
	v, err := s.Catalog.Duplicate(r.Context(), id)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, v)
}

// ---------------------------------------------------------------------------
// Fotos

const maxPhotosPerRequest = 30

func (s *Server) uploadPhotos(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "id")
	if !ok {
		return
	}
	if _, err := s.Catalog.Get(r.Context(), id); err != nil {
		writeErr(w, r, err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxPhotosPerRequest*media.MaxUploadBytes)
	if err := r.ParseMultipartForm(32 << 20); err != nil { //nolint:gosec // G120: cuerpo acotado por MaxBytesReader arriba
		writeError(w, http.StatusBadRequest, "No se pudieron leer los archivos: "+err.Error())
		return
	}
	defer func() { _ = r.MultipartForm.RemoveAll() }()

	files := r.MultipartForm.File["files"]
	if len(files) == 0 {
		writeError(w, http.StatusBadRequest, "Adjunta al menos una foto en el campo \"files\"")
		return
	}
	if len(files) > maxPhotosPerRequest {
		writeError(w, http.StatusBadRequest, "Sube como máximo "+strconv.Itoa(maxPhotosPerRequest)+" fotos a la vez")
		return
	}

	type failure struct {
		File  string `json:"file"`
		Error string `json:"error"`
	}
	var (
		added  []catalog.Photo
		failed []failure
	)
	for _, fh := range files {
		f, err := fh.Open()
		if err != nil {
			failed = append(failed, failure{fh.Filename, err.Error()})
			continue
		}
		processed, err := s.Media.Process(r.Context(), "v/"+strconv.FormatInt(id, 10), f)
		_ = f.Close()
		if err != nil {
			failed = append(failed, failure{fh.Filename, err.Error()})
			continue
		}
		p := catalog.Photo{VehicleID: id, Key: processed.Key, Width: processed.Width, Height: processed.Height}
		if err := s.Catalog.AddPhoto(r.Context(), &p); err != nil {
			_ = s.Media.Remove(r.Context(), processed.Key)
			failed = append(failed, failure{fh.Filename, err.Error()})
			continue
		}
		added = append(added, p)
	}
	status := http.StatusCreated
	if len(added) == 0 {
		status = http.StatusUnprocessableEntity
	}
	writeJSON(w, status, map[string]any{"added": added, "failed": failed})
}

func (s *Server) reorderPhotos(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		IDs []int64 `json:"ids"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if err := s.Catalog.ReorderPhotos(r.Context(), id, in.IDs); err != nil {
		writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) updatePhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "id")
	if !ok {
		return
	}
	photoID, ok := idParam(w, r, "photoID")
	if !ok {
		return
	}
	var in struct {
		Alt string `json:"alt"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if err := s.Catalog.UpdatePhotoAlt(r.Context(), id, photoID, in.Alt); err != nil {
		writeErr(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deletePhoto(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "id")
	if !ok {
		return
	}
	photoID, ok := idParam(w, r, "photoID")
	if !ok {
		return
	}
	p, err := s.Catalog.DeletePhoto(r.Context(), id, photoID)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	s.removePhoto(r.Context(), p.Key)
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------------------
// Marcas y modelos

func (s *Server) listBrands(w http.ResponseWriter, r *http.Request) {
	brands, err := s.Catalog.Brands(r.Context(), false)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, brands)
}

func (s *Server) createBrand(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	b, err := s.Catalog.CreateBrand(r.Context(), in.Name)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (s *Server) listModels(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "id")
	if !ok {
		return
	}
	models, err := s.Catalog.Models(r.Context(), id, false)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, models)
}

func (s *Server) createModel(w http.ResponseWriter, r *http.Request) {
	id, ok := idParam(w, r, "id")
	if !ok {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	m, err := s.Catalog.CreateModel(r.Context(), id, in.Name)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

// ---------------------------------------------------------------------------
// Ajustes y usuarios (solo admin)

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	site, err := s.Settings.Site(r.Context())
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, site)
}

func (s *Server) saveSettings(w http.ResponseWriter, r *http.Request) {
	var in settings.Site
	if !decodeJSON(w, r, &in) {
		return
	}
	saved, err := s.Settings.Save(r.Context(), in)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, saved)
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.Auth.Users(r.Context())
	if err != nil {
		writeErr(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string    `json:"email"`
		Name     string    `json:"name"`
		Password string    `json:"password"`
		Role     auth.Role `json:"role"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	u, err := s.Auth.CreateUser(r.Context(), in.Email, in.Name, in.Password, in.Role)
	if err != nil {
		status := http.StatusUnprocessableEntity
		if errors.Is(err, auth.ErrEmailTaken) {
			status = http.StatusConflict
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, u)
}
