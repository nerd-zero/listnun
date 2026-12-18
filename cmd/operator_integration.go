package main

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/lib/pq"
	"github.com/nerd-zero/listnun/models"
)

const (
	// operatorActivitySource is the activity log source of what the
	// operator API does to a workspace.
	operatorActivitySource = "operator"

	// operatorCreatedBy is recorded as the creator of keys made through
	// the operator API, which has no per-operator identity.
	operatorCreatedBy = "Operator API"
)

// operatorAPIKeyOut is a key created through the operator API. Key is the
// full credential (name:secret, as sent in HTTP basic auth) and is only
// returned now.
type operatorAPIKeyOut struct {
	ID     int            `json:"id"`
	Name   string         `json:"name"`
	Scopes pq.StringArray `json:"scopes"`
	Key    string         `json:"key"`
} // @name OperatorAPIKey

// operatorWebhookOut is an endpoint created through the operator API.
// Secret is the signing secret and is only returned now.
type operatorWebhookOut struct {
	ID     int            `json:"id"`
	URL    string         `json:"url"`
	Events pq.StringArray `json:"events"`
	Secret string         `json:"secret"`
} // @name OperatorWebhookEndpoint

func operatorAPIKeyFrom(k models.APIKeyWithSecret) operatorAPIKeyOut {
	return operatorAPIKeyOut{ID: k.ID, Name: k.Name, Scopes: k.Scopes, Key: k.Name + ":" + k.Secret}
}

// operatorTenantID returns the tenant in the path, or a 404 when it doesn't exist.
func (a *App) operatorTenantID(c echo.Context) (int, error) {
	id := getID(c)
	if _, err := a.operator.GetTenant(id); err != nil {
		return 0, echo.NewHTTPError(http.StatusNotFound, "tenant not found")
	}
	return id, nil
}

// pathID reads a numeric path parameter.
func pathID(c echo.Context, name string) (int, error) {
	id, _ := strconv.Atoi(c.Param(name))
	if id < 1 {
		return 0, echo.NewHTTPError(http.StatusBadRequest, "invalid ID")
	}
	return id, nil
}

// CreateOperatorTenantAPIKey creates an API key in a workspace.
//
//	@ID				createOperatorTenantAPIKey
//	@Summary		Create a tenant's API key (Operator API)
//	@Description	Fork-only, off by default (see [operator] config). Requires the Operator API bearer token. Same name and scope rules as the workspace's own API keys. `key` is the full credential (`name:lnk_live_…`) and is returned only once.
//	@Tags			operator
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int			true	"Tenant ID"
//	@Param			body	body		apiKeyReq	true	"Key name and scopes"
//	@Success		201		{object}	operatorAPIKeyOut
//	@Failure		400		{object}	echo.HTTPError
//	@Failure		401		{object}	echo.HTTPError
//	@Failure		404		{object}	echo.HTTPError
//	@Failure		409		{object}	echo.HTTPError	"A key has this name"
//	@Router			/api/operator/tenants/{id}/api-keys [post]
func (a *App) CreateOperatorTenantAPIKey(c echo.Context) error {
	id, err := a.operatorTenantID(c)
	if err != nil {
		return err
	}
	req, scopes, err := a.bindNewAPIKey(c)
	if err != nil {
		return err
	}

	out, err := a.core.CreateAPIKey(c.Request().Context(), id, req.Name, scopes, 0, operatorCreatedBy)
	if err != nil {
		return err
	}
	a.core.LogActivity(id, models.ActivityInfo, operatorActivitySource, "API key "+out.Name+" created")
	return c.JSON(http.StatusCreated, okResp{operatorAPIKeyFrom(out)})
}

// DeleteOperatorTenantAPIKey deletes a workspace's API key.
//
//	@ID				deleteOperatorTenantAPIKey
//	@Summary		Delete a tenant's API key (Operator API)
//	@Description	Fork-only, off by default (see [operator] config). Requires the Operator API bearer token.
//	@Tags			operator
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int	true	"Tenant ID"
//	@Param			keyId	path		int	true	"Key ID"
//	@Success		200		{object}	okResp
//	@Failure		401		{object}	echo.HTTPError
//	@Failure		404		{object}	echo.HTTPError
//	@Router			/api/operator/tenants/{id}/api-keys/{keyId} [delete]
func (a *App) DeleteOperatorTenantAPIKey(c echo.Context) error {
	id, err := a.operatorTenantID(c)
	if err != nil {
		return err
	}
	keyID, err := pathID(c, "keyId")
	if err != nil {
		return err
	}

	key, err := a.core.GetAPIKey(c.Request().Context(), id, keyID)
	if err != nil {
		return err
	}
	if err := a.core.DeleteAPIKey(c.Request().Context(), id, keyID); err != nil {
		return err
	}
	a.core.LogActivity(id, models.ActivityInfo, operatorActivitySource, "API key "+key.Name+" deleted")
	return c.JSON(http.StatusOK, okResp{true})
}

// CreateOperatorTenantWebhook adds a webhook endpoint to a workspace.
//
//	@ID				createOperatorTenantWebhook
//	@Summary		Add a tenant's webhook endpoint (Operator API)
//	@Description	Fork-only, off by default (see [operator] config). Requires the Operator API bearer token. Same URL and event rules as the workspace's own endpoints. `secret` (`whsec_…`) signs deliveries and is returned only once here.
//	@Tags			operator
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int					true	"Tenant ID"
//	@Param			body	body		webhookEndpointReq	true	"Endpoint"
//	@Success		201		{object}	operatorWebhookOut
//	@Failure		400		{object}	echo.HTTPError
//	@Failure		401		{object}	echo.HTTPError
//	@Failure		404		{object}	echo.HTTPError
//	@Router			/api/operator/tenants/{id}/webhooks [post]
func (a *App) CreateOperatorTenantWebhook(c echo.Context) error {
	id, err := a.operatorTenantID(c)
	if err != nil {
		return err
	}
	req, err := a.bindWebhookEndpoint(c)
	if err != nil {
		return err
	}

	ctx := c.Request().Context()
	ep, err := a.core.CreateWebhookEndpoint(ctx, id, req.URL, req.Events)
	if err != nil {
		return err
	}
	secret, err := a.core.GetWebhookEndpointSecret(ctx, id, ep.ID)
	if err != nil {
		return err
	}
	a.core.LogActivity(id, models.ActivityInfo, operatorActivitySource, "Webhook endpoint "+ep.URL+" added")
	return c.JSON(http.StatusCreated, okResp{operatorWebhookOut{ID: ep.ID, URL: ep.URL, Events: ep.Events, Secret: secret}})
}

// UpdateOperatorTenantWebhook changes a workspace's webhook endpoint.
//
//	@ID				updateOperatorTenantWebhook
//	@Summary		Update a tenant's webhook endpoint (Operator API)
//	@Description	Fork-only, off by default (see [operator] config). Requires the Operator API bearer token. Keeps the endpoint's secret.
//	@Tags			operator
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int					true	"Tenant ID"
//	@Param			whId	path		int					true	"Endpoint ID"
//	@Param			body	body		webhookEndpointReq	true	"Endpoint"
//	@Success		200		{object}	models.WebhookEndpoint
//	@Failure		400		{object}	echo.HTTPError
//	@Failure		401		{object}	echo.HTTPError
//	@Failure		404		{object}	echo.HTTPError
//	@Router			/api/operator/tenants/{id}/webhooks/{whId} [put]
func (a *App) UpdateOperatorTenantWebhook(c echo.Context) error {
	id, err := a.operatorTenantID(c)
	if err != nil {
		return err
	}
	whID, err := pathID(c, "whId")
	if err != nil {
		return err
	}
	req, err := a.bindWebhookEndpoint(c)
	if err != nil {
		return err
	}

	out, err := a.core.UpdateWebhookEndpoint(c.Request().Context(), id, whID, req.URL, req.Events, req.Status)
	if err != nil {
		return err
	}
	a.core.LogActivity(id, models.ActivityInfo, operatorActivitySource, "Webhook endpoint "+out.URL+" updated")
	return c.JSON(http.StatusOK, okResp{out})
}

// DeleteOperatorTenantWebhook removes a workspace's webhook endpoint.
//
//	@ID				deleteOperatorTenantWebhook
//	@Summary		Delete a tenant's webhook endpoint (Operator API)
//	@Description	Fork-only, off by default (see [operator] config). Requires the Operator API bearer token. Removes its delivery history too.
//	@Tags			operator
//	@Produce		json
//	@Security		BearerAuth
//	@Param			id		path		int	true	"Tenant ID"
//	@Param			whId	path		int	true	"Endpoint ID"
//	@Success		200		{object}	okResp
//	@Failure		401		{object}	echo.HTTPError
//	@Failure		404		{object}	echo.HTTPError
//	@Router			/api/operator/tenants/{id}/webhooks/{whId} [delete]
func (a *App) DeleteOperatorTenantWebhook(c echo.Context) error {
	id, err := a.operatorTenantID(c)
	if err != nil {
		return err
	}
	whID, err := pathID(c, "whId")
	if err != nil {
		return err
	}

	ep, err := a.core.GetWebhookEndpoint(c.Request().Context(), id, whID)
	if err != nil {
		return err
	}
	if err := a.core.DeleteWebhookEndpoint(c.Request().Context(), id, whID); err != nil {
		return err
	}
	a.core.LogActivity(id, models.ActivityInfo, operatorActivitySource, "Webhook endpoint "+ep.URL+" deleted")
	return c.JSON(http.StatusOK, okResp{true})
}
