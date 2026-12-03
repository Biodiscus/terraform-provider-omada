package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
)

// fakeNameLookup answers every lookup with the kind of object that was asked for.
type fakeNameLookup struct{}

func (fakeNameLookup) FindNetworkID(context.Context, string) (string, error) {
	return "network-id", nil
}
func (fakeNameLookup) FindPortProfileID(context.Context, string) (string, error) {
	return "port-profile-id", nil
}
func (fakeNameLookup) FindIPGroupID(context.Context, string) (string, error) {
	return "ip-group-id", nil
}
func (fakeNameLookup) FindWLANGroupID(context.Context, string) (string, error) {
	return "wlan-group-id", nil
}
func (fakeNameLookup) FindRateLimitProfileID(context.Context, string) (string, error) {
	return "rate-limit-id", nil
}
func (fakeNameLookup) FindRadiusProfileID(context.Context, string) (string, error) {
	return "radius-id", nil
}

func (fakeNameLookup) FindCertificateID(context.Context, string) (string, error) {
	return "certificate-id", nil
}

func TestEachDataSourceLooksUpItsOwnKindOfObject(t *testing.T) {
	cases := map[string]struct {
		newDataSource func() datasource.DataSource
		wantID        string
	}{
		"network":            {NewNetworkDataSource, "network-id"},
		"port profile":       {NewPortProfileDataSource, "port-profile-id"},
		"IP group":           {NewIPGroupDataSource, "ip-group-id"},
		"WLAN group":         {NewWLANGroupDataSource, "wlan-group-id"},
		"rate limit profile": {NewRateLimitProfileDataSource, "rate-limit-id"},
		"RADIUS profile":     {NewRadiusProfileDataSource, "radius-id"},
		"certificate":        {NewCertificateDataSource, "certificate-id"},
	}
	for kind, testCase := range cases {
		dataSource := testCase.newDataSource().(*nameLookupDataSource)

		id, err := dataSource.chooseFind(fakeNameLookup{})(t.Context(), "any name")

		if err != nil || id != testCase.wantID {
			t.Errorf("%s: id = %q, err = %v, want %q", kind, id, err, testCase.wantID)
		}
	}
}
