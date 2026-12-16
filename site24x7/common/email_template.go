package common

import (
	"github.com/hashicorp/terraform-plugin-sdk/helper/schema"
	"github.com/hashicorp/terraform-plugin-sdk/helper/validation"
	log "github.com/sirupsen/logrus"
	"github.com/site24x7/terraform-provider-site24x7/api"
	apierrors "github.com/site24x7/terraform-provider-site24x7/api/errors"
	"github.com/site24x7/terraform-provider-site24x7/site24x7"
)

var emailTemplateSchema = map[string]*schema.Schema{
	"display_name": {
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: validation.NoZeroValues,
		Description:  "Display name for the email template.",
	},
	"subject": {
		Type:         schema.TypeString,
		Required:     true,
		ValidateFunc: validation.NoZeroValues,
		Description:  "Subject of the alert email. Supports Site24x7 placeholders such as $MONITORNAME and $STATUS.",
	},
	"message": {
		Type:        schema.TypeString,
		Optional:    true,
		Description: "Content to be included in the alert email. Supports Site24x7 placeholders such as $LOCATIONS.",
	},
}

func ResourceSite24x7EmailTemplate() *schema.Resource {
	return &schema.Resource{
		Create: resourceSite24x7EmailTemplateCreate,
		Read:   resourceSite24x7EmailTemplateRead,
		Update: resourceSite24x7EmailTemplateUpdate,
		Delete: resourceSite24x7EmailTemplateDelete,
		Importer: &schema.ResourceImporter{
			State: schema.ImportStatePassthrough,
		},
		Schema: emailTemplateSchema,
	}
}

func resourceSite24x7EmailTemplateCreate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(site24x7.Client)

	created, err := client.EmailTemplates().Create(resourceDataToEmailTemplate(d))
	if err != nil {
		return err
	}

	d.SetId(created.TemplateID)

	return resourceSite24x7EmailTemplateRead(d, meta)
}

func resourceSite24x7EmailTemplateRead(d *schema.ResourceData, meta interface{}) error {
	client := meta.(site24x7.Client)

	emailTemplate, err := client.EmailTemplates().Get(d.Id())
	if err != nil {
		// The template was deleted outside Terraform. Drop it from state so the
		// next plan proposes recreating it rather than failing the refresh.
		if apierrors.IsNotFound(err) {
			log.Warnf("Email template %s no longer exists, removing it from state", d.Id())
			d.SetId("")
			return nil
		}
		return err
	}

	setEmailTemplateResourceData(d, emailTemplate)

	return nil
}

func resourceSite24x7EmailTemplateUpdate(d *schema.ResourceData, meta interface{}) error {
	client := meta.(site24x7.Client)

	_, err := client.EmailTemplates().Update(resourceDataToEmailTemplate(d))
	if err != nil {
		return err
	}

	return resourceSite24x7EmailTemplateRead(d, meta)
}

func resourceSite24x7EmailTemplateDelete(d *schema.ResourceData, meta interface{}) error {
	client := meta.(site24x7.Client)

	err := client.EmailTemplates().Delete(d.Id())
	if apierrors.IsNotFound(err) {
		return nil
	}

	return err
}

func resourceDataToEmailTemplate(d *schema.ResourceData) *api.EmailTemplate {
	return &api.EmailTemplate{
		TemplateID:  d.Id(),
		DisplayName: d.Get("display_name").(string),
		Subject:     d.Get("subject").(string),
		Message:     d.Get("message").(string),
	}
}

func setEmailTemplateResourceData(d *schema.ResourceData, emailTemplate *api.EmailTemplate) {
	d.Set("display_name", emailTemplate.DisplayName)
	d.Set("subject", emailTemplate.Subject)
	d.Set("message", emailTemplate.Message)
}
