package passport

import (
	"encoding/json"
	"log"
	"net/http"
)

func buildClientMetadataHandler(baseURL string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		metadata := map[string]any{
			"client_id":                  baseURL + "/client-metadata.json",
			"application_type":           "web",
			"client_name":                "PassportGo",
			"client_uri":                 baseURL,
			"dpop_bound_access_tokens":   true,
			"grant_types":                []string{"authorization_code", "refresh_token"},
			"redirect_uris":              []string{baseURL + "/auth/bluesky/callback"},
			"response_types":             []string{"code"},
			"scope":                      "atproto",
			"token_endpoint_auth_method": "none",
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(metadata); err != nil {
			log.Printf("encode client-metadata: %v", err)
		}
	})
}
