package web

import (
	"net/http"
	"sync"

	"github.com/go-chi/chi/v5"

	"github.com/chichorivera/autto/internal/auth"
)

// setupMu serializa el asistente para que dos peticiones simultáneas no creen dos admins.
var setupMu sync.Mutex

// mountSetupAPI registra el asistente de primera ejecución (/api/setup).
// Solo funciona mientras no exista ningún usuario.
func (s *Server) mountSetupAPI(r chi.Router) {
	r.Get("/setup", func(w http.ResponseWriter, r *http.Request) {
		has, err := s.Auth.HasUsers(r.Context())
		if err != nil {
			writeErr(w, r, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]bool{"needed": !has, "demo": s.Demo != nil})
	})
	r.Post("/setup", s.runSetup)
}

type setupInput struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	SiteName   string `json:"siteName"`
	WhatsApp   string `json:"whatsapp"`
	BrandColor string `json:"brandColor"`
}

func (s *Server) runSetup(w http.ResponseWriter, r *http.Request) {
	setupMu.Lock()
	defer setupMu.Unlock()

	ctx := r.Context()
	has, err := s.Auth.HasUsers(ctx)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	if has {
		writeError(w, http.StatusConflict, "La instalación ya está configurada. Inicia sesión en /admin")
		return
	}
	var in setupInput
	if !decodeJSON(w, r, &in) {
		return
	}
	if _, err := s.Auth.CreateUser(ctx, in.Email, in.Name, in.Password, auth.RoleAdmin); err != nil {
		writeError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	site, err := s.Settings.Site(ctx)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	if in.SiteName != "" {
		site.Name = in.SiteName
	}
	if in.WhatsApp != "" {
		site.WhatsApp = in.WhatsApp
	}
	if in.BrandColor != "" {
		site.BrandColor = in.BrandColor
	}
	site.SetupDone = true
	if _, err := s.Settings.Save(ctx, site); err != nil {
		writeErr(w, r, err)
		return
	}

	token, user, err := s.Auth.Login(ctx, in.Email, in.Password)
	if err != nil {
		writeErr(w, r, err)
		return
	}
	s.setSessionCookie(w, token)
	writeJSON(w, http.StatusCreated, user)
}
