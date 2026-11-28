package server

import (
	"encoding/json"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/mohan9182/financer/internal/errors"
	"github.com/mohan9182/financer/internal/model"
)

// reqStatementMapping is the save body: a name plus the opaque spec object.
type reqStatementMapping struct {
	Name string          `json:"name"`
	Spec json.RawMessage `json:"spec"`
}

// listStatementMappings returns {mappings: []} newest-updated first.
func (a *API) listStatementMappings(c *gin.Context) {
	mappings, err := a.statementMappingSvc.List(c.GetString(userIDKey))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, model.ListStatementMappings{Mappings: mappings})
}

// saveStatementMapping creates (201) or replaces by name (200).
func (a *API) saveStatementMapping(c *gin.Context) {
	var in reqStatementMapping
	if err := c.ShouldBindJSON(&in); err != nil {
		writeError(c, errors.BadRequest(err.Error()))
		return
	}
	out, created, err := a.statementMappingSvc.Save(c.GetString(userIDKey), in.Name, in.Spec)
	if err != nil {
		writeError(c, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, out)
}

func (a *API) deleteStatementMapping(c *gin.Context) {
	if err := a.statementMappingSvc.Delete(c.GetString(userIDKey), c.Param("id")); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
