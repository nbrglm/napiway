package go_sdk

import (
	"encoding/json"
	"fmt"
	"net/http"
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

// NewAmIFineReq creates a new instance of AmIFineReq with required fields as parameters
func NewAmIFineReq(

	APIKeyAuth string,

) *AmIFineReq {
	return &AmIFineReq{

		APIKeyAuth: APIKeyAuth,
	}
}

// WithSessionTokenAuth sets the (optional type) authentication parameter SessionTokenAuth and returns the modified AmIFineReq instance
func (o *AmIFineReq) WithSessionTokenAuth(value *string) *AmIFineReq {
	o.SessionTokenAuth = value
	return o
}

// ParseAmIFine200 creates a new instance of AmIFine200 by parsing a map[string]any
func ParseAmIFine200(resp *http.Response) (*AmIFine200, error) {
	result := new(AmIFine200)

	defer resp.Body.Close()
	if result.Body == nil {
		result.Body = new(AmIFineResponseBody)
	}
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(result.Body); err != nil {
		return nil, fmt.Errorf("error decoding response body for AmIFine200: %w", err)
	}

	return result, nil
}

// ParseAmIFine400 creates a new instance of AmIFine400 by parsing a map[string]any
func ParseAmIFine400(resp *http.Response) (*AmIFine400, error) {
	result := new(AmIFine400)

	defer resp.Body.Close()
	if result.Body == nil {
		result.Body = new(ErrorResponse)
	}
	decoder := json.NewDecoder(resp.Body)
	if err := decoder.Decode(result.Body); err != nil {
		return nil, fmt.Errorf("error decoding response body for AmIFine400: %w", err)
	}

	return result, nil
}
