package sap

import (
	"context"
	"net/http"
	"net/url"

	"github.com/omniboost/go-sap-b1-service-layer/utils"
)

func (c *Client) NewJournalVouchersPostRequest() JournalVouchersPostRequest {
	r := JournalVouchersPostRequest{
		client:  c,
		method:  http.MethodPost,
		headers: http.Header{},
		path:    "/b1s/v2/JournalVouchersService_Add",
	}

	r.queryParams = r.NewQueryParams()
	r.pathParams = r.NewPathParams()
	r.requestBody = r.NewRequestBody()
	return r
}

type JournalVouchersPostRequest struct {
	client      *Client
	queryParams *JournalVouchersPostRequestQueryParams
	path        string
	pathParams  *JournalVouchersPostRequestPathParams
	method      string
	headers     http.Header
	requestBody JournalVouchersPostRequestBody
}

func (r JournalVouchersPostRequest) NewQueryParams() *JournalVouchersPostRequestQueryParams {
	return &JournalVouchersPostRequestQueryParams{}
}

type JournalVouchersPostRequestQueryParams struct {
}

func (p JournalVouchersPostRequestQueryParams) ToURLValues() (url.Values, error) {
	encoder := utils.NewSchemaEncoder()
	encoder.RegisterEncoder(Date{}, utils.EncodeSchemaMarshaler)
	encoder.RegisterEncoder(DateTime{}, utils.EncodeSchemaMarshaler)
	params := url.Values{}

	err := encoder.Encode(p, params)
	if err != nil {
		return params, err
	}

	return params, nil
}

func (r *JournalVouchersPostRequest) QueryParams() *JournalVouchersPostRequestQueryParams {
	return r.queryParams
}

func (r JournalVouchersPostRequest) NewPathParams() *JournalVouchersPostRequestPathParams {
	return &JournalVouchersPostRequestPathParams{}
}

type JournalVouchersPostRequestPathParams struct {
}

func (p *JournalVouchersPostRequestPathParams) Params() map[string]string {
	return map[string]string{}
}

func (r *JournalVouchersPostRequest) Path() *string {
	return &r.path
}

func (r *JournalVouchersPostRequest) PathParams() *JournalVouchersPostRequestPathParams {
	return r.pathParams
}

func (r *JournalVouchersPostRequest) PathParamsInterface() PathParams {
	return r.pathParams
}

func (r *JournalVouchersPostRequest) SetMethod(method string) {
	r.method = method
}

func (r *JournalVouchersPostRequest) Method() string {
	return r.method
}

func (r JournalVouchersPostRequest) NewRequestBody() JournalVouchersPostRequestBody {
	return JournalVouchersPostRequestBody{}
}

type JournalVouchersPostRequestBody struct {
	JournalVoucher `json:"JournalVoucher"`
}

func (r *JournalVouchersPostRequest) RequestBody() *JournalVouchersPostRequestBody {
	return &r.requestBody
}

func (r *JournalVouchersPostRequest) RequestBodyInterface() interface{} {
	return &r.requestBody
}

func (r *JournalVouchersPostRequest) SetRequestBody(body JournalVouchersPostRequestBody) {
	r.requestBody = body
}

func (r *JournalVouchersPostRequest) NewResponseBody() *JournalVouchersPostResponseBody {
	return &JournalVouchersPostResponseBody{}
}

type JournalVouchersPostResponseBody struct {
	JournalVoucher `json:"JournalVoucher"`
}

func (r *JournalVouchersPostRequest) URL() *url.URL {
	u := r.client.GetEndpointURL(*r.Path(), r.PathParams())
	return &u
}

func (r *JournalVouchersPostRequest) Do(ctx context.Context) (JournalVouchersPostResponseBody, error) {
	// Create http request
	req, err := r.client.NewRequest(ctx, r)
	if err != nil {
		return *r.NewResponseBody(), err
	}

	err = r.client.InitSession(ctx, req)
	if err != nil {
		return *r.NewResponseBody(), err
	}

	// Process query parameters
	err = utils.AddQueryParamsToRequest(r.QueryParams(), req, false)
	if err != nil {
		return *r.NewResponseBody(), err
	}

	responseBody := r.NewResponseBody()
	_, err = r.client.Do(req, responseBody)
	return *responseBody, err
}
