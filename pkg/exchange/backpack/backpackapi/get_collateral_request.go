package backpackapi

import "github.com/c9s/requestgen"

//go:generate requestgen -method GET -url "/api/v1/capital/collateral" -type GetCollateralRequest -responseType MarginAccountSummary

type GetCollateralRequest struct {
	client requestgen.AuthenticatedAPIClient

	subaccountId *uint16 `param:"subaccountId,query"`
}