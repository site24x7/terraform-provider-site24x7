package common

import (
	"testing"

	"github.com/site24x7/terraform-provider-site24x7/api"
	"github.com/site24x7/terraform-provider-site24x7/rest"
	"github.com/site24x7/terraform-provider-site24x7/validation"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEmailTemplates(t *testing.T) {
	validation.RunTests(t, []*validation.EndpointTest{
		{
			Name:         "create email template",
			ExpectedVerb: "POST",
			ExpectedPath: "/email_templates",
			ExpectedBody: validation.Fixture(t, "requests/create_email_template.json"),
			StatusCode:   200,
			ResponseBody: validation.Fixture(t, "responses/get_email_template.json"),
			Fn: func(t *testing.T, c rest.Client) {
				created, err := NewEmailTemplates(c).Create(&api.EmailTemplate{
					DisplayName: "Down_Template",
					Subject:     "$MONITORNAME is $STATUS",
					Message:     "$MONITORNAME is $STATUS from $LOCATIONS",
				})
				require.NoError(t, err)
				assert.Equal(t, "726000000002465", created.TemplateID)
			},
		},
		{
			Name:         "get email template",
			ExpectedVerb: "GET",
			ExpectedPath: "/email_templates/726000000002465",
			StatusCode:   200,
			ResponseBody: validation.Fixture(t, "responses/get_email_template.json"),
			Fn: func(t *testing.T, c rest.Client) {
				emailTemplate, err := NewEmailTemplates(c).Get("726000000002465")
				require.NoError(t, err)

				expected := &api.EmailTemplate{
					TemplateID:  "726000000002465",
					DisplayName: "Down_Template",
					Subject:     "$MONITORNAME is $STATUS",
					Message:     "$MONITORNAME is $STATUS from $LOCATIONS",
				}

				assert.Equal(t, expected, emailTemplate)
			},
		},
		{
			Name:         "list email templates",
			ExpectedVerb: "GET",
			ExpectedPath: "/email_templates",
			StatusCode:   200,
			ResponseBody: validation.Fixture(t, "responses/list_email_templates.json"),
			Fn: func(t *testing.T, c rest.Client) {
				emailTemplates, err := NewEmailTemplates(c).List()
				require.NoError(t, err)

				expected := []*api.EmailTemplate{
					{
						TemplateID:  "726000000002465",
						DisplayName: "Down_Template",
						Subject:     "$MONITORNAME is $STATUS",
						Message:     "$MONITORNAME is $STATUS from $LOCATIONS",
					},
					{
						TemplateID:  "726000000002467",
						DisplayName: "Up_Template",
						Subject:     "$MONITORNAME is back $STATUS",
						Message:     "$MONITORNAME is $STATUS",
					},
				}

				assert.Equal(t, expected, emailTemplates)
			},
		},
		{
			Name:         "update email template",
			ExpectedVerb: "PUT",
			ExpectedPath: "/email_templates/726000000002465",
			// An empty message is still sent, so clearing it reaches the API.
			ExpectedBody: validation.Fixture(t, "requests/update_email_template.json"),
			StatusCode:   200,
			ResponseBody: validation.JsonAPIResponseBody(t, nil),
			Fn: func(t *testing.T, c rest.Client) {
				_, err := NewEmailTemplates(c).Update(&api.EmailTemplate{
					TemplateID:  "726000000002465",
					DisplayName: "Down_Template_Updated",
					Subject:     "$MONITORNAME is $STATUS",
				})
				require.NoError(t, err)
			},
		},
		{
			Name:         "delete email template",
			ExpectedVerb: "DELETE",
			ExpectedPath: "/email_templates/726000000002465",
			StatusCode:   200,
			Fn: func(t *testing.T, c rest.Client) {
				require.NoError(t, NewEmailTemplates(c).Delete("726000000002465"))
			},
		},
	})
}
