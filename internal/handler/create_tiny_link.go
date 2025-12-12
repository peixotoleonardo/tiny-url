package handler

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/peixotoleonardo/tiny-url/internal/dto"
	"github.com/peixotoleonardo/tiny-url/internal/server"
)

func (l *LinkHandler) Create(w http.ResponseWriter, r *http.Request) {
	var dto dto.CreateTinyLinkDTO

	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&dto); err != nil {
		res := server.Response{
			Status: http.StatusBadRequest,
			Body:   err,
		}

		res.SendJson(w)

		return
	}

	if err := dto.Validate(); err != nil {
		res := server.Response{
			Status: http.StatusBadRequest,
			Body:   err,
		}

		res.SendJson(w)

		return
	}

	if id, err := l.DAO.CreateLink(r.Context(), dto); err != nil {
		res := server.Response{
			Status: http.StatusInternalServerError,
			Body:   err,
		}

		res.SendJson(w)

		return
	} else {
		shortCode := base64.URLEncoding.EncodeToString([]byte(fmt.Sprintf("%d", id)))

		if err := l.DAO.SaveShortCode(r.Context(), id, shortCode); err != nil {
			res := server.Response{
				Status: http.StatusInternalServerError,
				Body:   err,
			}

			res.SendJson(w)

			return
		}

		res := server.Response{
			Status: http.StatusCreated,
			Body:   map[string]string{"short_code": shortCode},
		}

		res.SendJson(w)
	}
}
