// Copyright 2019 VMware, Inc.
// SPDX-License-Identifier: Mozilla Public License 2.0

package avi

import (
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"log"
)

func ResourceOAuth2ClientCredentialsSchema() map[string]*schema.Schema {
	return map[string]*schema.Schema{
		"audience": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"auth_method": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"auth_server_layer": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"client_id": {
			Type:     schema.TypeString,
			Required: true,
		},
		"client_name": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"client_secret": {
			Type:             schema.TypeString,
			Optional:         true,
			Computed:         true,
			Sensitive:        true,
			DiffSuppressFunc: suppressSensitiveFieldDiffs,
		},
		"configpb_attributes": {
			Type:     schema.TypeSet,
			Optional: true,
			Computed: true,
			Elem:     ResourceConfigPbAttributesSchema(),
		},
		"description": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"enable_secret_rotation": {
			Type:         schema.TypeString,
			Optional:     true,
			Computed:     true,
			ValidateFunc: validateBool,
		},
		"enabled_components": {
			Type:     schema.TypeList,
			Optional: true,
			Elem:     ResourceOAuth2ComponentSchema(),
		},
		"issuer_url": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"name": {
			Type:     schema.TypeString,
			Required: true,
		},
		"registered_at": {
			Type:         schema.TypeString,
			Optional:     true,
			Computed:     true,
			ValidateFunc: validateInteger,
		},
		"scopes": {
			Type:     schema.TypeList,
			Optional: true,
			Elem:     &schema.Schema{Type: schema.TypeString},
		},
		"secret_rotated_at": {
			Type:         schema.TypeString,
			Optional:     true,
			Computed:     true,
			ValidateFunc: validateInteger,
		},
		"tenant_ref": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
		"tls_config": {
			Type:     schema.TypeSet,
			Optional: true,
			Computed: true,
			Elem:     ResourceTlsConfigSchema(),
		},
		"token_endpoint": {
			Type:     schema.TypeString,
			Required: true,
		},
		"type": {
			Type:     schema.TypeString,
			Required: true,
			ForceNew: true,
		},
		"uuid": {
			Type:     schema.TypeString,
			Optional: true,
			Computed: true,
		},
	}
}

func resourceAviOAuth2ClientCredentials() *schema.Resource {
	return &schema.Resource{
		Create: resourceAviOAuth2ClientCredentialsCreate,
		Read:   ResourceAviOAuth2ClientCredentialsRead,
		Update: resourceAviOAuth2ClientCredentialsUpdate,
		Delete: resourceAviOAuth2ClientCredentialsDelete,
		Schema: ResourceOAuth2ClientCredentialsSchema(),
		Importer: &schema.ResourceImporter{
			State: ResourceOAuth2ClientCredentialsImporter,
		},
	}
}

func ResourceOAuth2ClientCredentialsImporter(d *schema.ResourceData, m interface{}) ([]*schema.ResourceData, error) {
	s := ResourceOAuth2ClientCredentialsSchema()
	return ResourceImporter(d, m, "oauth2clientcredentials", s)
}

func ResourceAviOAuth2ClientCredentialsRead(d *schema.ResourceData, meta interface{}) error {
	s := ResourceOAuth2ClientCredentialsSchema()
	err := APIRead(d, meta, "oauth2clientcredentials", s)
	if err != nil {
		log.Printf("[ERROR] in reading object %v\n", err)
	}
	return err
}

func resourceAviOAuth2ClientCredentialsCreate(d *schema.ResourceData, meta interface{}) error {
	s := ResourceOAuth2ClientCredentialsSchema()
	err := APICreate(d, meta, "oauth2clientcredentials", s)
	if err == nil {
		err = ResourceAviOAuth2ClientCredentialsRead(d, meta)
	}
	return err
}

func resourceAviOAuth2ClientCredentialsUpdate(d *schema.ResourceData, meta interface{}) error {
	s := ResourceOAuth2ClientCredentialsSchema()
	var err error
	err = APIUpdate(d, meta, "oauth2clientcredentials", s)
	if err == nil {
		err = ResourceAviOAuth2ClientCredentialsRead(d, meta)
	}
	return err
}

func resourceAviOAuth2ClientCredentialsDelete(d *schema.ResourceData, meta interface{}) error {
	var err error
	if APIDeleteSystemDefaultCheck(d) {
		return nil
	}
	err = APIDelete(d, meta, "oauth2clientcredentials")
	if err != nil {
		log.Printf("[ERROR] in deleting object %v\n", err)
	}
	return err
}
