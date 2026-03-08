package backpackapi

// 构造函数集合，用于创建各种请求对象
// 这些构造函数由 requestgen 自动生成在 *_requestgen.go 文件中
// 我们在这里提供兼容性包装

func (c *Client) NewGetMarketsRequest() *GetMarketsRequest {
	return &GetMarketsRequest{client: c}
}

func (c *Client) NewGetMarketRequest() *GetMarketRequest {
	return &GetMarketRequest{client: c}
}

func (c *Client) NewGetTickerRequest() *GetTickerRequest {
	return &GetTickerRequest{client: c}
}

func (c *Client) NewGetTickersRequest() *GetTickersRequest {
	return &GetTickersRequest{client: c}
}

func (c *Client) NewGetDepthRequest() *GetDepthRequest {
	return &GetDepthRequest{client: c}
}

func (c *Client) NewGetKLinesRequest() *GetKLinesRequest {
	return &GetKLinesRequest{client: c}
}

func (c *Client) NewGetAccountRequest() *GetAccountRequest {
	return &GetAccountRequest{client: c}
}

func (c *Client) NewGetBalancesRequest() *GetBalancesRequest {
	return &GetBalancesRequest{client: c}
}

func (c *Client) NewGetOpenOrdersRequest() *GetOpenOrdersRequest {
	return &GetOpenOrdersRequest{client: c}
}

func (c *Client) NewPlaceOrderRequest() *PlaceOrderRequest {
	return &PlaceOrderRequest{client: c}
}

func (c *Client) NewGetOrderRequest() *GetOrderRequest {
	return &GetOrderRequest{client: c}
}

func (c *Client) NewGetCollateralRequest() *GetCollateralRequest {
	return &GetCollateralRequest{client: c}
}