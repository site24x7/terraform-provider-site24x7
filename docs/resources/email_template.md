---
layout: "site24x7"
page_title: "Site24x7: site24x7_email_template"
sidebar_current: "docs-site24x7-resource-email-template"
description: |-
  Create and manage an alert email template in Site24x7.
---

# Resource: site24x7\_email\_template

Creates and manages an email template, which customises the subject and body of the alert emails Site24x7 sends. Attach a template to alerts by setting it as the `template_id` of a [`site24x7_notification_profile`](notification_profile.md).

Subject and message accept Site24x7 placeholders such as `$MONITORNAME`, `$STATUS` and `$LOCATIONS`. Use `$` as written: Terraform only interpolates `${...}`, so `$MONITORNAME` is passed through unchanged.

## Example Usage

```hcl
// Site24x7 Email Template API doc - https://www.site24x7.com/help/api/#email-templates
resource "site24x7_email_template" "down_template" {
  // (Required) Display name for the email template.
  display_name = "Down_Template"

  // (Required) Subject of the alert email.
  subject = "$MONITORNAME is $STATUS"

  // (Optional) Content to be included in the alert email.
  message = "$MONITORNAME is $STATUS from $LOCATIONS"
}

// Use the template in a notification profile.
resource "site24x7_notification_profile" "with_template" {
  profile_name = "Notify with custom email"
  template_id  = site24x7_email_template.down_template.id
}
```

## Attributes Reference

### Required

* `display_name` (String) Display name for the email template.
* `subject` (String) Subject of the alert email.

### Optional

* `message` (String) Content to be included in the alert email. Removing it from the configuration clears it in Site24x7.

### Read-Only

* `id` (String) The template ID (`template_id` in the API).

## Import

Email templates can be imported using the template ID:

```hcl
import {
  to = site24x7_email_template.down_template
  id = "726000000002465"
}
```

or, on Terraform older than 1.5:

```sh
terraform import site24x7_email_template.down_template 726000000002465
```

Refer to the [Site24x7 API documentation](https://www.site24x7.com/help/api/#email-templates) for more information about email templates.
