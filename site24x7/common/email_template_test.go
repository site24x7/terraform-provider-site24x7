package common

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
	"github.com/site24x7/terraform-provider-site24x7/api"
	apierrors "github.com/site24x7/terraform-provider-site24x7/api/errors"
	"github.com/site24x7/terraform-provider-site24x7/fake"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func emailTemplateTestResourceData(t *testing.T) *schema.ResourceData {
	return schema.TestResourceDataRaw(t, emailTemplateSchema, map[string]interface{}{
		"display_name": "Down_Template",
		"subject":      "$MONITORNAME is $STATUS",
		"message":      "$MONITORNAME is $STATUS from $LOCATIONS",
	})
}

func testEmailTemplate(templateID string) *api.EmailTemplate {
	return &api.EmailTemplate{
		TemplateID:  templateID,
		DisplayName: "Down_Template",
		Subject:     "$MONITORNAME is $STATUS",
		Message:     "$MONITORNAME is $STATUS from $LOCATIONS",
	}
}

func TestEmailTemplateCreate(t *testing.T) {
	d := emailTemplateTestResourceData(t)
	c := fake.NewClient()

	// The request carries no ID; the one in the response becomes the Terraform ID.
	c.FakeEmailTemplates.On("Create", testEmailTemplate("")).Return(testEmailTemplate("726000000002465"), nil).Once()
	c.FakeEmailTemplates.On("Get", "726000000002465").Return(testEmailTemplate("726000000002465"), nil).Once()

	require.NoError(t, resourceSite24x7EmailTemplateCreate(d, c))
	assert.Equal(t, "726000000002465", d.Id())
	assert.Equal(t, "Down_Template", d.Get("display_name"))

	failing := emailTemplateTestResourceData(t)
	c.FakeEmailTemplates.On("Create", testEmailTemplate("")).Return(nil, apierrors.NewStatusError(500, "error")).Once()

	assert.Equal(t, apierrors.NewStatusError(500, "error"), resourceSite24x7EmailTemplateCreate(failing, c))
	assert.Equal(t, "", failing.Id())
}

func TestEmailTemplateRead(t *testing.T) {
	d := emailTemplateTestResourceData(t)
	d.SetId("726000000002465")

	c := fake.NewClient()

	fromAPI := testEmailTemplate("726000000002465")
	fromAPI.Subject = "Changed in the UI"
	c.FakeEmailTemplates.On("Get", "726000000002465").Return(fromAPI, nil).Once()

	require.NoError(t, resourceSite24x7EmailTemplateRead(d, c))
	assert.Equal(t, "Changed in the UI", d.Get("subject"))

	c.FakeEmailTemplates.On("Get", "726000000002465").Return(nil, apierrors.NewStatusError(500, "error")).Once()

	assert.Equal(t, apierrors.NewStatusError(500, "error"), resourceSite24x7EmailTemplateRead(d, c))
}

// A template deleted outside Terraform is dropped from state rather than
// failing the refresh, so the next plan proposes recreating it.
func TestEmailTemplateReadDropsDeletedTemplate(t *testing.T) {
	d := emailTemplateTestResourceData(t)
	d.SetId("726000000002465")

	c := fake.NewClient()

	c.FakeEmailTemplates.On("Get", "726000000002465").Return(nil, apierrors.NewStatusError(404, "not found")).Once()

	require.NoError(t, resourceSite24x7EmailTemplateRead(d, c))
	assert.Equal(t, "", d.Id())
}

func TestEmailTemplateUpdate(t *testing.T) {
	d := emailTemplateTestResourceData(t)
	d.SetId("726000000002465")

	c := fake.NewClient()

	// The update request carries the ID, which the config alone does not.
	template := testEmailTemplate("726000000002465")
	c.FakeEmailTemplates.On("Update", template).Return(template, nil).Once()
	c.FakeEmailTemplates.On("Get", "726000000002465").Return(template, nil).Once()

	require.NoError(t, resourceSite24x7EmailTemplateUpdate(d, c))
	assert.Equal(t, "726000000002465", d.Id())

	c.FakeEmailTemplates.On("Update", template).Return(nil, apierrors.NewStatusError(500, "error")).Once()

	assert.Equal(t, apierrors.NewStatusError(500, "error"), resourceSite24x7EmailTemplateUpdate(d, c))
}

func TestEmailTemplateDelete(t *testing.T) {
	d := emailTemplateTestResourceData(t)
	d.SetId("726000000002465")

	c := fake.NewClient()

	c.FakeEmailTemplates.On("Delete", "726000000002465").Return(nil).Once()
	require.NoError(t, resourceSite24x7EmailTemplateDelete(d, c))

	// A template that is already gone is not an error.
	c.FakeEmailTemplates.On("Delete", "726000000002465").Return(apierrors.NewStatusError(404, "not found")).Once()
	require.NoError(t, resourceSite24x7EmailTemplateDelete(d, c))

	c.FakeEmailTemplates.On("Delete", "726000000002465").Return(apierrors.NewStatusError(500, "error")).Once()
	assert.Equal(t, apierrors.NewStatusError(500, "error"), resourceSite24x7EmailTemplateDelete(d, c))
}

func TestEmailTemplateDataSource(t *testing.T) {
	down := testEmailTemplate("726000000002465")
	up := &api.EmailTemplate{TemplateID: "726000000002467", DisplayName: "Up_Template", Subject: "$MONITORNAME is up"}

	c := fake.NewClient()
	c.FakeEmailTemplates.On("List").Return([]*api.EmailTemplate{down, up}, nil)

	d := schema.TestResourceDataRaw(t, emailTemplateDataSourceSchema, map[string]interface{}{"name_regex": "^Up_"})
	require.NoError(t, emailTemplateDataSourceRead(d, c))
	assert.Equal(t, "726000000002467", d.Id())
	assert.Equal(t, "$MONITORNAME is up", d.Get("subject"))

	// An ambiguous name is refused rather than resolved by API ordering.
	d = schema.TestResourceDataRaw(t, emailTemplateDataSourceSchema, map[string]interface{}{"name_regex": "_Template$"})
	err := emailTemplateDataSourceRead(d, c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "matched more than one email template")

	d = schema.TestResourceDataRaw(t, emailTemplateDataSourceSchema, map[string]interface{}{"name_regex": "nothing-matches"})
	err = emailTemplateDataSourceRead(d, c)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "Unable to find an email template")
}
