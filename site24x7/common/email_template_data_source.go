package common

import (
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/helper/validation"
	"github.com/site24x7/terraform-provider-site24x7/api"
	"github.com/site24x7/terraform-provider-site24x7/site24x7"
)

var emailTemplateDataSourceSchema = map[string]*schema.Schema{
	"name_regex": {
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: validation.NoZeroValues,
		Description:  "Regular expression matching the display name of the email template. Exactly one template must match.",
	},
	"display_name": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Display name of the matching email template.",
	},
	"subject": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Alert mail subject of the matching email template.",
	},
	"message": {
		Type:        schema.TypeString,
		Computed:    true,
		Description: "Content of the matching email template.",
	},
}

func DataSourceSite24x7EmailTemplate() *schema.Resource {
	return &schema.Resource{
		Read:   emailTemplateDataSourceRead,
		Schema: emailTemplateDataSourceSchema,
	}
}

func emailTemplateDataSourceRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(site24x7.Client)

	emailTemplates, err := client.EmailTemplates().List()
	if err != nil {
		return err
	}

	nameRegex := d.Get("name_regex").(string)
	pattern, err := regexp.Compile(nameRegex)
	if err != nil {
		return fmt.Errorf("name_regex %q is not a valid regular expression: %s", nameRegex, err)
	}

	// Refuse an ambiguous match rather than resolving it by API ordering.
	var match *api.EmailTemplate
	for _, emailTemplate := range emailTemplates {
		if !pattern.MatchString(emailTemplate.DisplayName) {
			continue
		}
		if match != nil {
			return fmt.Errorf("name_regex %q matched more than one email template (%q and %q); make it more specific",
				nameRegex, match.DisplayName, emailTemplate.DisplayName)
		}
		match = emailTemplate
	}

	if match == nil {
		return fmt.Errorf("Unable to find an email template matching the name %q", nameRegex)
	}

	d.SetId(match.TemplateID)
	setEmailTemplateResourceData(d, match)

	return nil
}
