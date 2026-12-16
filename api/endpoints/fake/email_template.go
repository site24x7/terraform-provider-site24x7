package fake

import (
	"github.com/site24x7/terraform-provider-site24x7/api"
	"github.com/site24x7/terraform-provider-site24x7/api/endpoints/common"
	"github.com/stretchr/testify/mock"
)

var _ common.EmailTemplates = &EmailTemplates{}

type EmailTemplates struct {
	mock.Mock
}

func (e *EmailTemplates) Get(templateID string) (*api.EmailTemplate, error) {
	args := e.Called(templateID)
	if obj, ok := args.Get(0).(*api.EmailTemplate); ok {
		return obj, args.Error(1)
	}
	return nil, args.Error(1)
}

func (e *EmailTemplates) Create(emailTemplate *api.EmailTemplate) (*api.EmailTemplate, error) {
	args := e.Called(emailTemplate)
	if obj, ok := args.Get(0).(*api.EmailTemplate); ok {
		return obj, args.Error(1)
	}
	return nil, args.Error(1)
}

func (e *EmailTemplates) Update(emailTemplate *api.EmailTemplate) (*api.EmailTemplate, error) {
	args := e.Called(emailTemplate)
	if obj, ok := args.Get(0).(*api.EmailTemplate); ok {
		return obj, args.Error(1)
	}
	return nil, args.Error(1)
}

func (e *EmailTemplates) Delete(templateID string) error {
	args := e.Called(templateID)
	return args.Error(0)
}

func (e *EmailTemplates) List() ([]*api.EmailTemplate, error) {
	args := e.Called()
	if obj, ok := args.Get(0).([]*api.EmailTemplate); ok {
		return obj, args.Error(1)
	}
	return nil, args.Error(1)
}
