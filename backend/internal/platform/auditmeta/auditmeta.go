// Package auditmeta builds audit entries from the current HTTP request.
package auditmeta

import (
	"net/http"

	"notifwa/internal/audit"
	"notifwa/internal/auth"
	"notifwa/internal/platform/httpapi"
)

// Entry returns an audit entry for the authenticated actor in r.
func Entry(r *http.Request, tenantID, action, resourceType, resourceID string) audit.Entry {
	entry := audit.Entry{
		TenantID:     tenantID,
		ActorType:    "user",
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		IP:           httpapi.ClientIP(r),
		RequestID:    httpapi.RequestIDFrom(r.Context()),
	}
	if actor, ok := auth.ActorFrom(r.Context()); ok {
		entry.ActorType = actor.Type
		if actor.Type == "api_key" {
			entry.ActorID = actor.KeyID
		} else {
			entry.ActorID = actor.User.ID
		}
		return entry
	}
	if user, ok := auth.UserFrom(r.Context()); ok {
		entry.ActorID = user.ID
	}
	return entry
}
