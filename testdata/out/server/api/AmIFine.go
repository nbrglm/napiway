package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const (
	AmIFineReqHTTPMethod = "GET"
	AmIFineReqRoutePath  = "/amifine"
)

// Check if the user is fine. This endpoint has optional authentication parameters.
type AmIFineReq struct {

	// All of the below (upto AUTH-ALL-END comment) are required for authentication

	// Required Authentication Method
	// Source: header "X-App-API-Key"
	//
	// Authentication method that denotes an API key passed in the request header.
	//
	// Format (NOT ENFORCED): api_key
	//
	APIKeyAuth string

	// AUTH-ALL-END

	// The following authentication methods are optional

	// Source: header "X-App-Session-Token"
	//
	// Authentication method that denotes a session token passed in the request header.
	//
	// Format (NOT ENFORCED): session_token
	//
	SessionTokenAuth *string

	// AUTH-OPTIONAL-END

	// NOTE: The RawBody field is not used here, as RequestBodyName and RawBody are mutually exclusive.
	// RawBody is only used in the golang client sdk generation, since that will make NewRequest functions more ergonomic to use for endpoints without a request body schema.
	// RawBody doesn't affect the structure of the request struct, and will not be unmarshalled/read by the server side NewRequest functions.
}

// Successful response indicating the user is fine.
type AmIFine200 struct {

	// Response body
	Body *AmIFineResponseBody
}

// Bad Request
type AmIFine400 struct {

	// Response body
	Body *ErrorResponse
}

// ParseAmIFineReq creates a new instance of AmIFineReq by parsing the http.Request
func ParseAmIFineReq(w http.ResponseWriter, r *http.Request) (*AmIFineReq, error) {
	req := AmIFineReq{}
	var err error
	// to silence unused variable error in case there are no parameters to parse
	_ = err

	// Parse path parameters, if any

	// Parse query parameters, if any

	// Parse header parameters, if any

	// Required auth, if any

	valAPIKey := r.Header.Get("X-App-API-Key")
	valAPIKey = strings.TrimSpace(valAPIKey)
	if valAPIKey == "" {
		return &AmIFineReq{}, fmt.Errorf("missing required authentication: header X-App-API-Key")
	} else {
		req.APIKeyAuth = valAPIKey
	}

	// Atleast one auth, if any

	// Optional auth, if any

	valSessionToken := r.Header.Get("X-App-Session-Token")
	valSessionToken = strings.TrimSpace(valSessionToken)
	if valSessionToken != "" {
		req.SessionTokenAuth = &valSessionToken
	}

	return &req, nil
}

func NewAmIFine200(

	body *AmIFineResponseBody,

) *AmIFine200 {
	return &AmIFine200{

		Body: body,
	}
}

// Write200 writes the AmIFine200 response to the http.ResponseWriter
//
// Note: THIS FUNCTION WILL CALL w.WriteHeader(), so ensure that no other calls to w.WriteHeader() are made before calling this function.
func (r *AmIFineReq) Write200(w http.ResponseWriter, resp *AmIFine200) error {
	// Set headers, if any

	// Set Content-Type
	w.Header().Set("Content-Type", "application/json")

	// Set status code and write the header
	w.WriteHeader(200)

	// Write body
	return json.NewEncoder(w).Encode(resp.Body)

}

func NewAmIFine400(

	body *ErrorResponse,

) *AmIFine400 {
	return &AmIFine400{

		Body: body,
	}
}

// Write400 writes the AmIFine400 response to the http.ResponseWriter
//
// Note: THIS FUNCTION WILL CALL w.WriteHeader(), so ensure that no other calls to w.WriteHeader() are made before calling this function.
func (r *AmIFineReq) Write400(w http.ResponseWriter, resp *AmIFine400) error {
	// Set headers, if any

	// Set Content-Type
	w.Header().Set("Content-Type", "application/json")

	// Set status code and write the header
	w.WriteHeader(400)

	// Write body
	return json.NewEncoder(w).Encode(resp.Body)

}
