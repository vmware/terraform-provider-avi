<!--
    Copyright 2021 VMware, Inc.
    SPDX-License-Identifier: Mozilla Public License 2.0
-->
---
layout: "avi"
page_title: "AVI: avi_oauth2clientcredentials"
sidebar_current: "docs-avi-datasource-oauth2clientcredentials"
description: |-
  Get information of Avi OAuth2ClientCredentials.
---

# avi_oauth2clientcredentials

This data source is used to to get avi_oauth2clientcredentials objects.

## Example Usage

```hcl
data "avi_oauth2clientcredentials" "foo_oauth2clientcredentials" {
    uuid = "oauth2clientcredentials-f9cf6b3e-a411-436f-95e2-2982ba2b217b"
    name = "foo"
}
```

## Argument Reference

* `name` - (Optional) Search OAuth2ClientCredentials by name.
* `uuid` - (Optional) Search OAuth2ClientCredentials by uuid.

## Attributes Reference

In addition to all arguments above, the following attributes are exported:

* `audience` - Audience of the access token. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `auth_method` - How the client secret is sent to the token endpoint. Private key jwt is not supported. Enum options - OIDC_CLIENT_AUTH_SECRET_BASIC, OIDC_CLIENT_AUTH_SECRET_POST, OIDC_CLIENT_AUTH_PRIVATE_KEY_JWT. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `auth_server_layer` - Layer of the authorization server, as returned at registration. Set only for vcf registered clients. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `client_id` - Client id at the authorization server. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `client_name` - Client name in the registration token of a registered client. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `client_secret` - Client secret. Optional with mutual tls. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `configpb_attributes` - Protobuf versioning for config pbs. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `description` - Description of the oauth2clientcredentials. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `enable_secret_rotation` - Rotate client secret per the rotation policy. Field introduced in 32.2.1. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `enabled_components` - Components enabled for oauth 2.0 access with this client. Field introduced in 32.1.6. Maximum of 64 items allowed. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `issuer_url` - Issuer url of the authorization server of a registered client. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `name` - Name of the oauth2clientcredentials. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `registered_at` - Time a registered client was registered, in seconds since epoch. Field introduced in 32.1.6. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `scopes` - Scopes requested for the access token. Field introduced in 32.1.6. Maximum of 16 items allowed. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `secret_rotated_at` - Time the secret of a registered client was last set, rotated or reset, in seconds since epoch. Field introduced in 32.1.6. Unit is sec. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `tenant_ref` - Tenant of the oauth2clientcredentials. It is a reference to an object of type tenant. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `tls_config` - Tls settings for the token endpoint, including the mutual tls client certificate. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `token_endpoint` - Https url of the oauth 2.0 token endpoint. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `type` - Type of the client. Cannot be changed. Enum options - OAUTH2_CLIENT_CREDENTIALS_TYPE_EAAS, OAUTH2_CLIENT_CREDENTIALS_TYPE_VCF_REGISTERED. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.
* `uuid` - Uuid of the oauth2clientcredentials. Field introduced in 32.1.6. Allowed with any value in enterprise, essentials, basic, enterprise with cloud services edition.

