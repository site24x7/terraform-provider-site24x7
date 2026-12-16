---
layout: "site24x7"
page_title: "Site24x7: site24x7_email_template"
sidebar_current: "docs-site24x7-datasource-email-template"
description: |-
  Get information about an alert email template in Site24x7.
---

# Data Source: site24x7\_email\_template

Looks up an existing email template by display name, for example to reference it from a notification profile without hard-coding its ID.

## Example Usage

```hcl
// Site24x7 Email Template API doc - https://www.site24x7.com/help/api/#email-templates
data "site24x7_email_template" "down_template" {
  // (Required) Regular expression matching the template's display name.
  name_regex = "^Down_Template$"
}

output "down_template_id" {
  value = data.site24x7_email_template.down_template.id
}
```

## Attributes Reference

### Required

* `name_regex` (String) Regular expression matching the display name of the email template. Exactly one template must match: the lookup fails when none match, and also when more than one does, so the result never depends on API ordering. Anchor the pattern (`^...$`) to match one name exactly.

### Read-Only

* `id` (String) The template ID.
* `display_name` (String) Display name of the matching template.
* `subject` (String) Alert mail subject of the matching template.
* `message` (String) Content of the matching template.

Refer to the [Site24x7 API documentation](https://www.site24x7.com/help/api/#email-templates) for more information about email templates.
