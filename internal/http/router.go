package http

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
	"github.com/pararti/effective-mobile/docs"
	"github.com/pararti/effective-mobile/internal/config"
	"github.com/pararti/effective-mobile/internal/models"
	"github.com/pararti/effective-mobile/internal/repository"
	"github.com/pararti/effective-mobile/internal/service"
	httpSwagger "github.com/swaggo/http-swagger"
)

// @title Subscriptions API
// @version 1.0
// @description REST API для управления онлайн-подписками и подсчёта расходов.
// @BasePath /api/v1

type RouterDeps struct {
	svc    *service.Service
	logger *slog.Logger
	cfg    *config.Config
}

func NewRouter(svc *service.Service, logger *slog.Logger) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer)
	r.Use(accessLog(logger))

	docs.SwaggerInfo.BasePath = "/api/v1"

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/subscriptions", func(r chi.Router) {
			r.Post("/", createSub(svc))
			r.Get("/", listSubs(svc))
			r.Get("/total", totalCost(svc))
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", getSub(svc))
				r.Put("/", updateSub(svc))
				r.Delete("/", deleteSub(svc))
			})
		})

		r.Route("/services", func(r chi.Router) {
			r.Post("/", createService(svc))
			r.Get("/", listServices(svc))
			r.Route("/{id}", func(r chi.Router) {
				r.Get("/", getService(svc))
				r.Put("/", updateService(svc))
				r.Delete("/", deleteService(svc))
			})
		})
	})

	return r
}

func accessLog(logger *slog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			logger.Info("access",
				"method", r.Method,
				"url", r.URL.String(),
				"status", ww.Status(),
				"bytes", ww.BytesWritten(),
				"duration(ms)", time.Since(start).Milliseconds(),
				"req_id", middleware.GetReqID(r.Context()),
			)
		})
	}
}

type createReq struct {
	ServiceID   *string `json:"service_id,omitempty" example:"f8773cec-fe26-4698-b3bf-c9b84e306e42"`
	ServiceName *string `json:"service_name,omitempty" example:""`
	Price       int     `json:"price" example:"400"`
	UserID      string  `json:"user_id" example:"42773cec-4226-4698-42bf-c9b84e306e42"`
	StartDate   string  `json:"start_date" example:"09-2025"`
	EndDate     *string `json:"end_date,omitempty" example:"10-2025"`
}

// @Summary Создать подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param body body createReq true "Параметры (start_date поддерживает форматы: MM-YYYY, YYYY-MM-DD, DD-MM-YYYY, YYYY/MM/DD, DD/MM/YYYY, MM/DD/YYYY, MM/YYYY)"
// @Success 201 {object} models.Subscription
// @Failure 400 {object} map[string]string
// @Router /subscriptions/ [post]
func createSub(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in createReq
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json")
			return
		}
		userID, err := uuid.Parse(in.UserID)
		if err != nil {
			writeErr(w, 400, "invalid user_id")
			return
		}
		start, err := models.ParseMonth(in.StartDate)
		if err != nil {
			writeErr(w, 400, "invalid start_date")
			return
		}
		var end *time.Time
		if in.EndDate != nil && strings.TrimSpace(*in.EndDate) != "" {
			t, err := models.ParseMonth(*in.EndDate)
			if err != nil {
				writeErr(w, 400, "invalid end_date")
				return
			}
			end = &t
		}
		var serviceID uuid.UUID
		if in.ServiceID != nil && *in.ServiceID != "" {
			tmp, err := uuid.Parse(*in.ServiceID)
			if err != nil {
				writeErr(w, 400, "invalid service_id")
				return
			}
			serviceID = tmp
		}
		sname := strings.TrimSpace(derefStr(in.ServiceName))

		obj := &models.Subscription{
			ServiceID: serviceID,
			Price:     in.Price,
			UserID:    userID,
			StartDate: start,
			EndDate:   end,
		}
		out, err := svc.Create(r.Context(), obj, strPtrOrNil(sname), true)
		if err != nil {
			writeErr(w, 400, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, out)
	}
}

func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// @Summary Получить подписку
// @Tags subscriptions
// @Produce json
// @Param id path string true "UUID"
// @Success 200 {object} models.Subscription
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{id}/ [get]
func getSub(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		out, err := svc.GetByID(r.Context(), id)
		if err != nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

type updateReq = createReq

// @Summary Обновить подписку
// @Tags subscriptions
// @Accept json
// @Produce json
// @Param id path string true "UUID"
// @Param body body updateReq true "Параметры (start_date поддерживает форматы: MM-YYYY, YYYY-MM-DD, DD-MM-YYYY, YYYY/MM/DD, DD/MM/YYYY, MM/DD/YYYY, MM/YYYY)"
// @Success 200 {object} models.Subscription
// @Failure 400 {object} map[string]string
// @Router /subscriptions/{id}/ [put]
func updateSub(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		var in updateReq
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeErr(w, http.StatusBadRequest, "invalid json")
			return
		}
		userID, err := uuid.Parse(in.UserID)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid user_id")
			return
		}
		start, err := models.ParseMonth(in.StartDate)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid start_date")
			return
		}
		var end *time.Time
		if in.EndDate != nil && strings.TrimSpace(*in.EndDate) != "" {
			t, err := models.ParseMonth(*in.EndDate)
			if err != nil {
				writeErr(w, http.StatusBadRequest, "invalid end_date")
				return
			}
			end = &t
		}
		var serviceID2 uuid.UUID
		if in.ServiceID != nil && *in.ServiceID != "" {
			tmp, err := uuid.Parse(*in.ServiceID)
			if err != nil {
				writeErr(w, http.StatusBadRequest, "invalid service_id")
				return
			}
			serviceID2 = tmp
		}
		sname2 := strings.TrimSpace(derefStr(in.ServiceName))
		obj := &models.Subscription{
			ServiceID: serviceID2,
			Price:     in.Price,
			UserID:    userID,
			StartDate: start,
			EndDate:   end,
		}
		out, err := svc.Update(r.Context(), id, obj, strPtrOrNil(sname2), true)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, out)
	}
}

// @Summary Удалить подписку
// @Tags subscriptions
// @Param id path string true "UUID"
// @Success 204
// @Failure 404 {object} map[string]string
// @Router /subscriptions/{id}/ [delete]
func deleteSub(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		if err := svc.Delete(r.Context(), id); err != nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// @Summary Список подписок
// @Tags subscriptions
// @Produce json
// @Param user_id query string false "UUID"
// @Param service_name query string false "LIKE (ILIKE)"
// @Param limit query int false "<=1000"
// @Param offset query int false "offset"
// @Success 200 {array} models.Subscription
// @Router /subscriptions/ [get]
func listSubs(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var (
			userIDStr   = r.URL.Query().Get("user_id")
			serviceName = r.URL.Query().Get("service_name")
			limit       = atoiDefault(r.URL.Query().Get("limit"), 100)
			offset      = atoiDefault(r.URL.Query().Get("offset"), 0)
		)
		var uid *uuid.UUID
		if userIDStr != "" {
			u, err := uuid.Parse(userIDStr)
			if err != nil {
				writeErr(w, http.StatusBadRequest, "invalid user_id")
				return
			}
			uid = &u
		}
		var sn *string
		if strings.TrimSpace(serviceName) != "" {
			// поддержим ILIKE %name%
			like := "%" + serviceName + "%"
			sn = &like
		}
		items, err := svc.List(r.Context(), repository.ListFilter{
			UserID: uid, ServiceName: sn, Limit: limit, Offset: offset,
		})
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusOK, items)
	}
}

// @Summary Суммарная стоимость за период
// @Tags subscriptions
// @Produce json
// @Param from query string true "Дата начала периода (форматы: MM-YYYY, YYYY-MM-DD, DD-MM-YYYY, YYYY/MM/DD, DD/MM/YYYY, MM/DD/YYYY)"
// @Param to query string true "Дата окончания периода (форматы: MM-YYYY, YYYY-MM-DD, DD-MM-YYYY, YYYY/MM/DD, DD/MM/YYYY, MM/DD/YYYY)"
// @Param user_id query string false "UUID пользователя для фильтрации"
// @Param service_name query string false "Название сервиса для фильтрации (ILIKE)"
// @Success 200 {object} map[string]int64
// @Router /subscriptions/total [get]
func totalCost(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fromStr := r.URL.Query().Get("from")
		toStr := r.URL.Query().Get("to")
		if fromStr == "" || toStr == "" {
			writeErr(w, http.StatusBadRequest, "from/to are required (MM-YYYY)")
			return
		}
		from, err := models.ParseMonth(fromStr)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid from")
			return
		}
		to, err := models.ParseMonth(toStr)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid to")
			return
		}
		var uid *uuid.UUID
		if s := r.URL.Query().Get("user_id"); s != "" {
			u, err := uuid.Parse(s)
			if err != nil {
				writeErr(w, http.StatusBadRequest, "invalid user_id")
				return
			}
			uid = &u
		}
		var sn *string
		if s := r.URL.Query().Get("service_name"); strings.TrimSpace(s) != "" {
			like := "%" + s + "%"
			sn = &like
		}
		total, err := svc.Total(r.Context(), from, to, uid, sn)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]int64{"total": total})
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func atoiDefault(s string, def int) int {
	if s == "" {
		return def
	}
	n := 0
	for _, c := range s {
		if c < '0' || c > '9' {
			return def
		}
		n = n*10 + int(c-'0')
	}
	return n
}

type serviceCreateReq struct {
	Name string `json:"name"`
}

// @Summary Создать сервис
// @Tags services
// @Accept json
// @Produce json
// @Param body body serviceCreateReq true "Параметры"
// @Success 201 {object} models.Service
// @Failure 400 {object} map[string]string
// @Router /services/ [post]
func createService(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in serviceCreateReq
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || strings.TrimSpace(in.Name) == "" {
			writeErr(w, http.StatusBadRequest, "invalid json or empty name")
			return
		}
		s, err := svc.CreateService(r.Context(), in.Name)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusCreated, s)
	}
}

// @Summary Получить сервис
// @Tags services
// @Produce json
// @Param id path string true "UUID"
// @Success 200 {object} models.Service
// @Failure 404 {object} map[string]string
// @Router /services/{id}/ [get]
func getService(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		s, err := svc.GetServiceByID(r.Context(), id)
		if err != nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		writeJSON(w, http.StatusOK, s)
	}
}

// @Summary Обновить сервис
// @Tags services
// @Accept json
// @Produce json
// @Param id path string true "UUID"
// @Param body body serviceCreateReq true "Параметры"
// @Success 200 {object} models.Service
// @Failure 400 {object} map[string]string
// @Router /services/{id}/ [put]
func updateService(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		var in serviceCreateReq
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil || strings.TrimSpace(in.Name) == "" {
			writeErr(w, http.StatusBadRequest, "invalid json or empty name")
			return
		}
		s, err := svc.UpdateService(r.Context(), id, in.Name)
		if err != nil {
			writeErr(w, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, s)
	}
}

// @Summary Удалить сервис
// @Tags services
// @Param id path string true "UUID"
// @Success 204
// @Failure 404 {object} map[string]string
// @Router /services/{id}/ [delete]
func deleteService(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := uuid.Parse(chi.URLParam(r, "id"))
		if err != nil {
			writeErr(w, http.StatusBadRequest, "invalid id")
			return
		}
		if err := svc.DeleteService(r.Context(), id); err != nil {
			writeErr(w, http.StatusNotFound, "not found")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// @Summary Список сервисов
// @Tags services
// @Produce json
// @Param name query string false "LIKE (ILIKE)"
// @Param limit query int false "<=1000"
// @Param offset query int false "offset"
// @Success 200 {array} models.Service
// @Router /services/ [get]
func listServices(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimSpace(r.URL.Query().Get("name"))
		limit := atoiDefault(r.URL.Query().Get("limit"), 100)
		offset := atoiDefault(r.URL.Query().Get("offset"), 0)
		var q string
		if name != "" {
			q = "%" + name + "%"
		}
		items, err := svc.ListServices(r.Context(), q, limit, offset)
		if err != nil {
			writeErr(w, http.StatusInternalServerError, "internal error")
			return
		}
		writeJSON(w, http.StatusOK, items)
	}
}
