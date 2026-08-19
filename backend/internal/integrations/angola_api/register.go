package angola_api

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all Angola API nodes
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = angolaIconDefault
	}

	// 1. Validation Group
	r.Register(GetValidateBIDescriptor(icon), ExecuteValidateBI)
	r.Register(GetValidateNIFDescriptor(icon), ExecuteValidateNIF)
	r.Register(GetValidatePhoneDescriptor(icon), ExecuteValidatePhone)
	r.Register(GetValidatePassportDescriptor(icon), ExecuteValidatePassport)

	// 2. Finance Group
	r.Register(GetExchangeRatesDescriptor(icon), ExecuteExchangeRates)
	r.Register(GetInterestRatesDescriptor(icon), ExecuteInterestRates)
	r.Register(GetBanksDescriptor(icon), ExecuteBanks)

	// 3. Geography Group
	r.Register(GetProvincesDescriptor(icon), ExecuteProvinces)
	r.Register(GetMunicipalitiesDescriptor(icon), ExecuteMunicipalities)
}
