package hubspot

import (
	"github.com/gelsoncosta/autoyetu/internal/node_definition"
)

// RegisterWithIcon registers all HubSpot triggers, actions, and dynamic resource fetchers in the NodeRegistry
func RegisterWithIcon(r *node_definition.NodeRegistry, icon string) {
	if icon == "" {
		icon = hubspotIconDefault
	}

	// Register dynamic resource fetchers
	RegisterResources()

	// Triggers (4)
	r.Register(GetOnContactCreatedDescriptor(icon), ExecuteOnContactCreated)
	r.Register(GetOnContactUpdatedDescriptor(icon), ExecuteOnContactUpdated)
	r.Register(GetOnDealCreatedDescriptor(icon), ExecuteOnDealCreated)
	r.Register(GetOnDealStageChangedDescriptor(icon), ExecuteOnDealStageChanged)

	// Contact Actions (5)
	r.Register(GetCreateContactDescriptor(icon), ExecuteCreateContact)
	r.Register(GetUpdateContactDescriptor(icon), ExecuteUpdateContact)
	r.Register(GetGetContactDescriptor(icon), ExecuteGetContact)
	r.Register(GetSearchContactsDescriptor(icon), ExecuteSearchContacts)
	r.Register(GetDeleteContactDescriptor(icon), ExecuteDeleteContact)

	// Company Actions (4)
	r.Register(GetCreateCompanyDescriptor(icon), ExecuteCreateCompany)
	r.Register(GetUpdateCompanyDescriptor(icon), ExecuteUpdateCompany)
	r.Register(GetGetCompanyDescriptor(icon), ExecuteGetCompany)
	r.Register(GetSearchCompaniesDescriptor(icon), ExecuteSearchCompanies)

	// Deal Actions (4)
	r.Register(GetCreateDealDescriptor(icon), ExecuteCreateDeal)
	r.Register(GetUpdateDealDescriptor(icon), ExecuteUpdateDeal)
	r.Register(GetGetDealDescriptor(icon), ExecuteGetDeal)
	r.Register(GetAssociateObjectsDescriptor(icon), ExecuteAssociateObjects)

	// Ticket & Task Actions (2)
	r.Register(GetCreateTicketDescriptor(icon), ExecuteCreateTicket)
	r.Register(GetCreateTaskDescriptor(icon), ExecuteCreateTask)
}
