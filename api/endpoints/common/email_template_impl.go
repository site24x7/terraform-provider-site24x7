package common

import (
	"github.com/site24x7/terraform-provider-site24x7/api"
	"github.com/site24x7/terraform-provider-site24x7/rest"
)

// EmailTemplates manages alert email templates. Every verb uses the plural
// /email_templates path.
type EmailTemplates interface {
	Get(templateID string) (*api.EmailTemplate, error)
	Create(emailTemplate *api.EmailTemplate) (*api.EmailTemplate, error)
	Update(emailTemplate *api.EmailTemplate) (*api.EmailTemplate, error)
	Delete(templateID string) error
	List() ([]*api.EmailTemplate, error)
}

type emailTemplates struct {
	client rest.Client
}

func NewEmailTemplates(client rest.Client) EmailTemplates {
	return &emailTemplates{
		client: client,
	}
}

func (c *emailTemplates) Get(templateID string) (*api.EmailTemplate, error) {
	emailTemplate := &api.EmailTemplate{}
	err := c.client.
		Get().
		Resource("email_templates").
		ResourceID(templateID).
		Do().
		Parse(emailTemplate)

	return emailTemplate, err
}

func (c *emailTemplates) Create(emailTemplate *api.EmailTemplate) (*api.EmailTemplate, error) {
	newEmailTemplate := &api.EmailTemplate{}
	err := c.client.
		Post().
		Resource("email_templates").
		AddHeader("Content-Type", "application/json;charset=UTF-8").
		Body(emailTemplate).
		Do().
		Parse(newEmailTemplate)

	return newEmailTemplate, err
}

func (c *emailTemplates) Update(emailTemplate *api.EmailTemplate) (*api.EmailTemplate, error) {
	updatedEmailTemplate := &api.EmailTemplate{}
	err := c.client.
		Put().
		Resource("email_templates").
		ResourceID(emailTemplate.TemplateID).
		AddHeader("Content-Type", "application/json;charset=UTF-8").
		Body(emailTemplate).
		Do().
		Parse(updatedEmailTemplate)

	return updatedEmailTemplate, err
}

func (c *emailTemplates) Delete(templateID string) error {
	return c.client.
		Delete().
		Resource("email_templates").
		ResourceID(templateID).
		Do().
		Err()
}

func (c *emailTemplates) List() ([]*api.EmailTemplate, error) {
	emailTemplates := []*api.EmailTemplate{}
	err := c.client.
		Get().
		Resource("email_templates").
		Do().
		Parse(&emailTemplates)

	return emailTemplates, err
}
