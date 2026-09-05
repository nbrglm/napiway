package spec

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

type Specification struct {
	// This is used in documentation.
	Name string `yaml:"name"`
	// This is used as the main identifier for the API, and will be used in code generation.
	ApiName     string `yaml:"apiName"`
	Version     string `yaml:"version"`
	Description string `yaml:"description"`

	// The website or documentation URL for the API
	Website *string `yaml:"website,omitempty"`

	// Contact email for the API
	Contact *string `yaml:"contact,omitempty"`

	// License information for the API, e.g., "MIT", "Apache-2.0", etc.
	//
	// This is an optional and freeform field.
	License *string `yaml:"license,omitempty"`

	GoServer *GoServerGeneration `yaml:"goServer,omitempty"`

	GoSDK *GoSDKGeneration `yaml:"goSdk,omitempty"`

	TsSDK *TsSDKGeneration `yaml:"tsSdk,omitempty"`

	// The schemas used in the API.
	//
	// Each schema represents a data model that can be used in request bodies, response bodies, etc.
	Schemas []*Schema `yaml:"schemas"`

	// All possible authentication methods for the API.
	Auth []AuthMethod `yaml:"auth,omitempty"`

	// List of endpoint definitions.
	//
	// This will be used in code generation and documentation.
	Endpoints []*Endpoint `yaml:"endpoints"`
}

func (s *Specification) Validate() error {
	if s == nil {
		return fmt.Errorf("config is required")
	}

	if s.ApiName == "" {
		return fmt.Errorf("apiName is required")
	}

	if s.Version == "" {
		return fmt.Errorf("version is required")
	}

	for _, endpoint := range s.Endpoints {
		if err := endpoint.Validate(s.Auth); err != nil {
			return fmt.Errorf("endpoint %s: %w", endpoint.Name, err)
		}
	}

	for i, am := range s.Auth {
		if err := am.Validate(); err != nil {
			return fmt.Errorf("auth method %d: %w", i, err)
		}
	}

	if s.GoServer == nil && s.GoSDK == nil && s.TsSDK == nil {
		return fmt.Errorf("at least one of goServer, goSdk, or tsSdk generation must be specified")
	}

	if s.GoServer != nil {
		if err := s.GoServer.Validate(); err != nil {
			return fmt.Errorf("invalid goServer configuration: %w", err)
		}
	}

	if s.GoSDK != nil {
		if err := s.GoSDK.Validate(); err != nil {
			return fmt.Errorf("invalid goSdk configuration: %w", err)
		}
	}

	if s.TsSDK != nil {
		if err := s.TsSDK.Validate(); err != nil {
			return fmt.Errorf("invalid tsSdk configuration: %w", err)
		}
	}

	return nil
}

type Schema struct {
	// Name of the schema, e.g., "User", "Post", etc.
	Name string `yaml:"name"`

	// Description of the schema
	Description *string `yaml:"description,omitempty"`

	// The fields of the schema
	Properties []*SchemaField `yaml:"properties,omitempty"`

	// Mutually-exclusive with Properties.
	//
	// If this is set, Properties must be empty.
	//
	// Generates an enum type in the generated code, where the possible values are specified in this Enum field and the name is specified in the Name field.
	Enum []string `yaml:"enum,omitempty"`
}

func (s *Schema) Validate() error {
	if s == nil {
		return fmt.Errorf("schema is nil")
	}
	s.Name = strings.TrimSpace(s.Name)
	if s.Name == "" {
		return fmt.Errorf("name is required for schema")
	}
	if len(s.Properties) == 0 && len(s.Enum) == 0 {
		return fmt.Errorf("Either one property or enum values must be provided for schema %s", s.Name)
	}
	if len(s.Properties) > 0 && len(s.Enum) > 0 {
		return fmt.Errorf("Properties and Enum cannot both be set for schema %s", s.Name)
	}
	if len(s.Properties) > 0 {
		for _, prop := range s.Properties {
			if err := prop.Validate(); err != nil {
				return fmt.Errorf("property %s: %w", prop.Name, err)
			}
		}
	}
	if len(s.Enum) > 0 {
		for _, enumValue := range s.Enum {
			if strings.TrimSpace(enumValue) == "" {
				return fmt.Errorf("enum value cannot be empty")
			}
			// if the value is not a valid Go identifier, return an error, since it will be used as a constant name in the generated code.
			if !isValidGoIdentifier(enumValue) {
				return fmt.Errorf("enum value '%s' is not a valid Go identifier", enumValue)
			}
		}
	}
	return nil
}

func isValidGoIdentifier(enumValue string) bool {
	if enumValue == "" {
		return false
	}
	for i, r := range enumValue {
		if i == 0 {
			if !unicode.IsLetter(r) && r != '_' {
				return false
			}
		} else {
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
				return false
			}
		}
	}
	return true
}

type SchemaFieldType string

const (
	SchemaFieldTypeString         SchemaFieldType = "string"
	SchemaFieldTypeInteger        SchemaFieldType = "int"
	SchemaFieldTypeDouble         SchemaFieldType = "double"
	SchemaFieldTypeBoolean        SchemaFieldType = "boolean"
	SchemaFieldTypeFreeFormObject SchemaFieldType = "freeFormObject"
)

func (sft SchemaFieldType) Validate() error {
	switch sft {
	case SchemaFieldTypeString, SchemaFieldTypeInteger, SchemaFieldTypeDouble, SchemaFieldTypeBoolean, SchemaFieldTypeFreeFormObject:
		return nil
	default:
		// if the first alphabet is uppercase, it's likely a reference to another schema, which is valid.
		// if not, it's an invalid schema field type.
		if string(sft) == "" || !unicode.IsUpper(rune(sft[0])) {
			return fmt.Errorf("invalid schema field type: %s", sft)
		}
		return nil
	}
}

type SchemaField struct {
	// Name of the field, e.g., "Id", "Name", "Email", etc.
	//
	// Always PascalCase, as this will be used for code generation.
	Name string `yaml:"name"`

	// Description of the field
	Description *string `yaml:"description,omitempty"`

	// Type of the field
	//
	// For primitive types, this must be one of "string", "int", "double", "boolean", or "freeFormObject".
	//
	// For custom types, this can be the name of another schema defined in the Schemas section.
	Type SchemaFieldType `yaml:"type"`

	// Indicates whether the field is an array of the specified type
	IsArray bool `yaml:"isArray,omitempty"`

	// Indicates whether the field is required
	Required bool `yaml:"required,omitempty"`

	// For string and array types, indicates whether the field must be non-empty
	//
	// If it is an array of strings, this means the array elements must be non-empty (i.e. non-empty strings, etc.)
	NonEmpty bool `yaml:"nonEmpty,omitempty"`
}

func (sf *SchemaField) Validate() error {
	if sf == nil {
		return fmt.Errorf("schema field is nil")
	}
	sf.Name = strings.TrimSpace(sf.Name)
	if sf.Name == "" {
		return fmt.Errorf("name is required for schema field")
	}

	if sf.NonEmpty {
		if !sf.IsArray {
			switch sf.Type {
			case SchemaFieldTypeString:
				break
			default:
				return fmt.Errorf("nonEmpty is only applicable for string and array types, not for type %s", sf.Type)
			}
		}

		if !sf.Required {
			return fmt.Errorf("nonEmpty cannot be true if the field is not required")
		}
	}
	if err := sf.Type.Validate(); err != nil {
		return fmt.Errorf("invalid type for schema field %s: %w", sf.Name, err)
	}
	return nil
}

// GoServerGeneration contains configuration for generating Go server code.
//
// It generates models and helper functions for the specified API endpoints.
//
// The generated code will be saved in the specified output directory.
//
// The generated files:
// - helpers.go -> Contains the Per-Endpoint Request DecodeAndValidate functions for the API endpoints.
// - models.go -> Contains the models for request and per-status response bodies.
type GoServerGeneration struct {
	// OutputDir is the directory where the generated server code will be saved
	OutputDir string `yaml:"outputDir"`

	// PackageName is the Go module name for the generated server code
	//
	// Usually, this is same as the last part of the output directory path.
	PackageName string `yaml:"packageName"`
}

func (g *GoServerGeneration) Validate() error {
	if g == nil {
		return fmt.Errorf("goServer configuration is required")
	}
	if g.OutputDir == "" {
		return fmt.Errorf("outputDir is required for goServer generation")
	}
	if g.PackageName == "" {
		return fmt.Errorf("moduleName is required for goServer generation")
	}
	return nil
}

// GoSDKGeneration contains configuration for generating Go SDK code.
//
// It generates client code for the specified API endpoints.
//
// The generated code will be saved in the specified output directory.
//
// The generated files:
// - client.go -> Contains the client struct and methods for calling the API endpoints.
// - models.go -> Contains the models for request and per-status response bodies.
// - go.mod -> The Go module file for the generated SDK.
// - .gitignore -> The gitignore file for the generated SDK.
// - README.md -> The readme file for the generated SDK.
type GoSDKGeneration struct {
	// OutputDir is the directory where the generated SDK will be saved
	OutputDir string `yaml:"outputDir"`

	// The module name for the generated SDK
	//
	// E.g. "github.com/username/project/sdk"
	ModuleName string `yaml:"moduleName"`

	// Specify a file which holds the license for the generated sdk
	//
	// If not specified, the generator will not add a LICENSE file.
	LicenseFile *string `yaml:"licenseFile,omitempty"`
}

func (g *GoSDKGeneration) Validate() error {
	if g == nil {
		return fmt.Errorf("goSdk configuration is required")
	}

	if g.OutputDir == "" {
		return fmt.Errorf("outputDir is required for goSdk generation")
	}

	if g.ModuleName == "" {
		return fmt.Errorf("moduleName is required for goSdk generation")
	}
	return nil
}

// TsSDKGeneration contains configuration for generating TypeScript SDK code.
//
// It generates client code for the specified API endpoints.
//
// The generated code will be saved in the specified output directory.
//
// The generated files:
// - client.ts -> Contains the client class and methods for calling the API endpoints.
// - models.ts -> Contains the models for request and per-status response bodies.
// - package.json -> The npm package file for the generated SDK.
// - tsconfig.json -> The TypeScript configuration file for the generated SDK.
// - .gitignore -> The gitignore file for the generated SDK.
// - README.md -> The readme file for the generated SDK.
type TsSDKGeneration struct {
	// OutputDir is the directory where the generated SDK will be saved
	OutputDir string `yaml:"outputDir"`

	// The npm package name for the generated SDK (package.json name field)
	PackageName string `yaml:"packageName"`

	// The registry URL for the generated SDK (e.g. npm registry URL)
	//
	// This is an optional field, used for documentation purposes in the generated README.md and .npmrc files.
	RegistryURL *string `yaml:"registryUrl,omitempty"`

	// internal, not from user input, used to keep track of the original scope name if the registry URL is provided and the package name is in the format of @scope/name.
	ScopeName string `yaml:"-"`

	// A brief description of the SDK (package.json description field)
	Description *string `yaml:"description,omitempty"`

	// The author of the SDK (package.json author field)
	Author *string `yaml:"author,omitempty"`

	// The license for the SDK (package.json license field)
	License *string `yaml:"license,omitempty"`

	// The repository URL for the SDK (package.json repository.url field)
	Repository *string `yaml:"repository,omitempty"`

	// The website or documentation URL for the SDK (package.json homepage field)
	Website *string `yaml:"website,omitempty"`

	// Keywords for the SDK (package.json keywords field)
	Keywords []string `yaml:"keywords,omitempty"`

	// Specify a file which holds the license for the generated sdk
	//
	// If not specified, the generator will not add a LICENSE file.
	LicenseFile *string `yaml:"licenseFile,omitempty"`
}

func (t *TsSDKGeneration) Validate() error {
	if t == nil {
		return fmt.Errorf("tsSdk configuration is required")
	}
	if t.OutputDir == "" {
		return fmt.Errorf("outputDir is required for tsSdk generation")
	}
	if t.PackageName == "" {
		return fmt.Errorf("packageName is required for tsSdk generation")
	}
	if t.RegistryURL != nil {
		if *t.RegistryURL == "" {
			return fmt.Errorf("registryUrl must be nonempty if provided for tsSdk generation")
		}

		if !strings.HasPrefix(t.PackageName, "@") && !strings.Contains(t.PackageName, "/") {
			return fmt.Errorf("packageName must be a valid npm package name (must start with @ or contain a /) if registryUrl is provided for tsSdk generation")
		}

		if strings.HasPrefix(t.PackageName, "@") {
			parts := strings.SplitN(t.PackageName, "/", 2)
			if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
				return fmt.Errorf("packageName must be in the format of @scope/name if registryUrl is provided for tsSdk generation")
			}
			t.ScopeName = parts[0]
		}
	}
	return nil
}

type EndpointAuthMode string

const (
	EndpointAuthModeRequireAll EndpointAuthMode = "all"
	EndpointAuthModeRequireAny EndpointAuthMode = "any"
)

// EndpointAuthentication defines the authentication requirements for an endpoint.
//
// It specifies which authentication methods must be satisfied to access the endpoint.
// If both `All` and `Any` are specified, both conditions must be satisfied.
// If neither is specified, the endpoint does not require authentication.
//
// Example:
//
//	auth:
//	  all:
//	    - "apiKey"
//	  any:
//	    - "refreshToken"
//	    - "sessionToken"
//
// In the above example, the endpoint requires the "apiKey" authentication method to be satisfied,
// and at least one of "refreshToken" or "sessionToken" to be satisfied.
type EndpointAuthentication struct {
	// List of IDs of authentication methods that must be satisfied for this endpoint.
	All []string `yaml:"all"`

	// List of IDs of authentication methods where at least one must be satisfied for this endpoint.
	Any []string `yaml:"any"`

	// List of IDs of authentication methods that are optional for this endpoint.
	//
	// If specified, these authentication methods can be used to access the endpoint, but are not required.
	Optional []string `yaml:"optional,omitempty"`
}

func (ea *EndpointAuthentication) Validate(globalAuth []AuthMethod) error {
	if ea == nil {
		return nil
	}
	authIDs := make([]string, 0)
	for _, am := range globalAuth {
		authIDs = append(authIDs, am.ID)
	}
	for _, id := range ea.All {
		if !slices.Contains(authIDs, id) {
			return fmt.Errorf("all: unknown auth method: %s", id)
		}
	}
	for _, id := range ea.Any {
		if !slices.Contains(authIDs, id) {
			return fmt.Errorf("any: unknown auth method: %s", id)
		}
	}
	for _, id := range ea.Optional {
		if !slices.Contains(authIDs, id) {
			return fmt.Errorf("optional: unknown auth method: %s", id)
		}
	}
	return nil
}

type AuthMethodType string

const (
	AuthMethodHeader AuthMethodType = "header"
)

type AuthMethod struct {
	// This id is referenced by endpoints to specify which authentication methods to use.
	ID string `yaml:"id"`

	// Name of the header to be used for authentication.
	Name string `yaml:"name"`

	// Name of the transport (e.g. header name)
	//
	// This must be the name you want to use for the header in the actual HTTP request.
	TransportName string `yaml:"transportName"`

	Type        AuthMethodType `yaml:"type"`
	Description *string        `yaml:"description,omitempty"`

	// Optional format string for the header value.
	//
	// Freeform text, e.g., "Bearer {token}", "Token {token}", "jwt" etc.
	//
	// NOT ENFORCED, just for documentation purposes.
	Format *string `yaml:"format,omitempty"`
}

func (am *AuthMethod) Validate() error {
	if am.Name == "" {
		return fmt.Errorf("name is required")
	}
	switch am.Type {
	case AuthMethodHeader:
		// valid
	default:
		return fmt.Errorf("invalid type: %s", am.Type)
	}
	return nil
}

type EndpointMethod string

const (
	EndpointMethodGet    EndpointMethod = "GET"
	EndpointMethodPost   EndpointMethod = "POST"
	EndpointMethodPut    EndpointMethod = "PUT"
	EndpointMethodDelete EndpointMethod = "DELETE"
)

type Endpoint struct {
	// Name of the endpoint
	// This is a unique identifier for the endpoint, used in code generation and documentation.
	// It should be in PascalCase, e.g., "GetUser", "CreatePost", etc.
	Name string `yaml:"name"`

	// HTTP method for the endpoint, e.g., "GET", "POST", "PUT", "DELETE", etc.
	Method EndpointMethod `yaml:"method"`

	// Path of the endpoint, e.g., "/users", "/posts/{id}", etc.
	//
	// This is a required field.
	// It should be a valid URL path.
	Path string `yaml:"path"`

	// Content type for the request, if empty, defaults to application/json
	ContentType *string `yaml:"contentType,omitempty"`

	// Description of the endpoint
	Description *string `yaml:"description,omitempty"`

	// Path parameters for the request
	PathParams []Param `yaml:"pathParams,omitempty"`

	// Headers for the request
	//
	// No need to specify authentication headers here,
	// those will be handled via the `auth` field.
	Headers []Param `yaml:"headers,omitempty"`

	// Query parameters for the request
	QueryParams []Param `yaml:"queryParams,omitempty"`

	// Authentication requirements for this endpoint.
	//
	// If omitted, the endpoint does not require authentication.
	Auth *EndpointAuthentication `yaml:"auth,omitempty"`

	// The body for the endpoint
	//
	// Pass the name of the body schema defined in the Schemas section, if any.
	BodyName *string `yaml:"bodyName,omitempty"`

	// Indicates whether the request body should be ignored by the generated code
	// and only focus on other aspects of the request, such as headers, query parameters, path parameters, etc.
	RawBody bool `yaml:"rawBody,omitempty"`

	// Maximum allowed request body size in bytes, if any
	//
	// Nil, a default limit will be applied (256 KB).
	MaxBodyBytes *int64

	// List of responses
	Responses []*Response `yaml:"responses,omitempty"`
}

func (e *Endpoint) Validate(authMethods []AuthMethod) error {
	if e == nil {
		return fmt.Errorf("endpoint is nil")
	}
	switch e.Method {
	case EndpointMethodGet, EndpointMethodPost, EndpointMethodPut, EndpointMethodDelete:
		// valid
	default:
		return fmt.Errorf("invalid method: %s", e.Method)
	}
	if e.Path == "" {
		return fmt.Errorf("path is required")
	}
	if e.ContentType == nil || *e.ContentType == "" {
		defaultContentType := "application/json"
		e.ContentType = &defaultContentType
	}
	// if e.BodyName != nil {
	// 	if err := e.BodyName.Validate(); err != nil {
	// 		return fmt.Errorf("request: %w", err)
	// 	}
	// }
	// no validation here
	// TODO: check bodyname validation during code generation data gathering step
	for _, resp := range e.Responses {
		code := resp.Status
		if code < 100 || code > 599 {
			return fmt.Errorf("response %d: invalid HTTP status code", code)
		}
		if err := resp.Validate(); err != nil {
			return fmt.Errorf("response %d: %w", code, err)
		}
	}
	for i, pp := range e.PathParams {
		if err := pp.Validate(); err != nil {
			return fmt.Errorf("pathParam %d: %w", i, err)
		}
	}
	for i, header := range e.Headers {
		if err := header.Validate(); err != nil {
			return fmt.Errorf("header %d: %w", i, err)
		}
	}
	for i, qp := range e.QueryParams {
		if err := qp.Validate(); err != nil {
			return fmt.Errorf("queryParam %d: %w", i, err)
		}
	}
	if e.Auth != nil {
		// Note: global auth methods are not passed here for validation.
		// This should be handled in Specification.Validate.
		if err := e.Auth.Validate(authMethods); err != nil {
			return fmt.Errorf("auth: %w", err)
		}
	}

	if e.RawBody && e.BodyName != nil {
		return fmt.Errorf("rawBody cannot be true if bodyName is specified")
	}
	return nil
}

type Response struct {
	Status int `yaml:"status"`
	// Description of the response
	Description *string `yaml:"description,omitempty"`

	// Response headers
	Headers []Param `yaml:"headers,omitempty"`

	ContentType *string `yaml:"contentType,omitempty"`

	// Response body Name
	//
	// Pass the name of the body schema defined in the Schemas section, if any.
	BodyName *string `yaml:"bodyName,omitempty"`

	// Indicates whether the response body should be ignored by the generated code
	//
	// This makes the generated code only set the status code and headers, without trying to include the response body.
	RawBody bool `yaml:"rawBody,omitempty"`
}

func (r *Response) Validate() error {
	if r == nil {
		return fmt.Errorf("response is nil")
	}
	if r.ContentType == nil || *r.ContentType == "" {
		defaultContentType := "application/json"
		r.ContentType = &defaultContentType
	}
	for i, header := range r.Headers {
		if err := header.Validate(); err != nil {
			return fmt.Errorf("header %d: %w", i, err)
		}
	}
	if r.RawBody && r.BodyName != nil {
		return fmt.Errorf("rawBody cannot be true if bodyName is specified")
	}
	return nil
}

type ParamType string

const (
	ParamTypeString  ParamType = "string"
	ParamTypeInteger ParamType = "int"
	ParamTypeDouble  ParamType = "double"
	ParamTypeBoolean ParamType = "boolean"
)

type Param struct {
	// Name of the parameter
	Name string `yaml:"name"`

	// Name of the parameter in transport (e.g. header name, query param name, path param name)
	//
	// This should be the exact name as it appears in the HTTP request.
	TransportName string `yaml:"transportName"`

	// Type of the parameter
	Type ParamType `yaml:"type"`

	// Description of the parameter
	Description *string `yaml:"description,omitempty"`

	// Whether the parameter is required
	//
	// For string, required also means non-empty.
	Required bool `yaml:"required,omitempty"`

	// NOOP! only kept for error purposes.
	//
	// Users might assume they can specify nonEmpty here, hence to show we do not support this
	// we use this field to throw an error during validation if they specify it.
	NonEmpty bool `yaml:"nonEmpty,omitempty"`
}

func (p *Param) Validate() error {
	if p == nil {
		return fmt.Errorf("param is nil")
	}
	if p.Name == "" {
		return fmt.Errorf("name is required")
	}
	if p.TransportName == "" {
		return fmt.Errorf("transportName is required")
	}
	// Required semantics:
	// - string: must be present and non-empty
	// - number/boolean: must be present
	switch p.Type {
	case ParamTypeString, ParamTypeInteger, ParamTypeDouble, ParamTypeBoolean:
		// valid
	default:
		return fmt.Errorf("invalid param type: %s", p.Type)
	}
	if p.NonEmpty {
		return fmt.Errorf("nonEmpty is not supported for params, use required instead. When you specify required: true for a string param, it will be treated as non-empty. Number/boolean params cannot be non-empty, they can only be required or optional.")
	}
	return nil
}
