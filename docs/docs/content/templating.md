# Templating

A template is a re-usable HTML design that can be used across campaigns and transactional messages. Most commonly, templates have standard header and footer areas with logos and branding elements, where campaign content is inserted in the middle.

listnun supports [Go template](https://pkg.go.dev/text/template) expressions that lets you create powerful, dynamic HTML templates. It also integrates 100+ useful [Sprig template functions](https://masterminds.github.io/sprig/).

!!! Warning
    Sprig template functions are powerful and Turing-complete, allowing programming of complex behaviour in templates. This means that it is also possible to program undesired behaviour, such as overloading memory on the host by concatenating large strings in a loop. Ensure that templating (campaigns, templates) permissions are given only to trusted users.

## Campaign templates
Campaign templates are used in an e-mail campaigns. They are managed under **Campaigns › Templates** and picked on the Content step of the campaign editor.

## Transactional templates
Transactional templates are used for sending transactional messages through the API. They are managed under **Developers › Email templates**. See [Transactional email](developers/transactional.md).

## Template expressions

There are several template functions and expressions that can be used in campaign and template bodies. They are written in the form `{{ .Subscriber.Email }}`, that is, an expression between double curly braces `{{` and `}}`. Template expressions are supported in:

- Campaign body and alt body
- Campaign subject
- Campaign headers
- Transactional message body and alt body
- Transactional message subject

### Subscriber fields

| Expression                    | Description                                                                                  |
| ----------------------------- | -------------------------------------------------------------------------------------------- |
| `{{ .Subscriber.UUID }}`      | The randomly generated unique ID of the subscriber                                           |
| `{{ .Subscriber.Email }}`     | E-mail ID of the subscriber                                                                  |
| `{{ .Subscriber.Name }}`      | Name of the subscriber                                                                       |
| `{{ .Subscriber.FirstName }}` | First name of the subscriber (automatically extracted from the name)                         |
| `{{ .Subscriber.LastName }}`  | Last name of the subscriber (automatically extracted from the name)                          |
| `{{ .Subscriber.Status }}`    | Status of the subscriber (enabled, disabled, blocklisted)                                    |
| `{{ .Subscriber.Attribs }}`   | Map of arbitrary attributes. Fields can be accessed with `.`, eg: `.Subscriber.Attribs.city` |
| `{{ .Subscriber.CreatedAt }}` | Timestamp when the subscriber was first added                                                |
| `{{ .Subscriber.UpdatedAt }}` | Timestamp when the subscriber was modified                                                   |

### Campaigns

| Expression            | Description                                              |
| --------------------- | -------------------------------------------------------- |
| `{{ .Campaign.UUID }}`      | The randomly generated unique ID of the campaign         |
| `{{ .Campaign.Name }}`      | Internal name of the campaign                            |
| `{{ .Campaign.Subject }}`   | E-mail subject of the campaign                           |
| `{{ .Campaign.FromEmail }}` | The e-mail address from which the campaign is being sent |

### Functions

| Function                             | Description                                                                                                                                           |
|--------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------|
| `{{ Date "2006-01-01" }}`            | Prints the current datetime for the given format expressed as a [Go date layout](https://yourbasic.org/golang/format-parse-string-time-date-example/) |
| `{{ TrackLink "https://link.com" }}` | Takes a URL and generates a tracking URL over it. For use in campaign bodies and templates.                                                           |
| `https://link.com@TrackLink`         | Shorthand for `TrackLink`. Eg: `<a href="https://link.com@TrackLink">Link</a>`                                                                        |
| `{{ TrackView }}`                    | Inserts a single tracking pixel. Should only be used once, ideally in the template footer.                                                            |
| `{{ UnsubscribeURL }}`               | Unsubscription and Manage preferences URL. Ideal for use in the template footer.                                                                      |
| `{{ UnsubscribeURL }}?manage=true`   | Direct URL to Manage Preferences page.                                                                                                                |
| `{{ MessageURL }}`                   | URL to view the hosted version of an e-mail message.                                                                                                  |
| `{{ OptinURL }}`                     | URL to the double opt-in confirmation page.                                                                                                           |
| `{{ Safe "<!-- comment -->" }}`      | Add any HTML code as it is.                                                                                                                           |


### Sprig functions
listnun integrates the Sprig library that offers 100+ utility functions for working with strings, numbers, dates etc. that can be used in templating. Refer to the [Sprig documentation](https://masterminds.github.io/sprig/) for the full list of functions.


### Example template

The expression `{{ template "content" . }}` should appear exactly once in every template denoting the spot where an e-mail's content is inserted. Here's a sample HTML e-mail that has a fixed header and footer that inserts the content in the middle.

```html
<!DOCTYPE html>
<html>
  <head>
    <style>
      body {
        background: #eee;
        font-family: Arial, sans-serif;
        font-size: 6px;
        color: #111;
      }
      header {
        border-bottom: 1px solid #ddd;
        padding-bottom: 30px;
        margin-bottom: 30px;
      }
      .container {
        background: #fff;
        width: 450px;
        margin: 0 auto;
        padding: 30px;
      }
    </style>
  </head>
  <body>
    <section class="container">
      <header>
        <!-- This will appear in the header of all e-mails.
             The subscriber's name will be automatically inserted here. //-->
        Hi {{ .Subscriber.FirstName }}!
      </header>

      <!-- This is where the e-mail body will be inserted //-->
      <div class="content">
        {{ template "content" . }}
      </div>

      <footer>
        Copyright 2019. All rights Reserved.
      </footer>

      <!-- The tracking pixel will be inserted here //-->
      {{ TrackView }}
    </section>
  </body>
</html>
```

!!! info
    For use with plaintext campaigns, create a template with no HTML content and just the placeholder `{{ template "content" . }}`

### Example campaign body

Campaign bodies can be composed using the built-in WYSIWYG editor or as raw HTML documents. Assuming that the subscriber has a set of [attributes defined](querying-and-segmentation.md#sample-attributes), this example shows how to render those values in a campaign.

```
Hey, did you notice how the template showed your first name?
Your last name is {{.Subscriber.LastName }}.

You have done {{ .Subscriber.Attribs.projects }} projects.


{{ if eq .Subscriber.Attribs.city "Bengaluru" }}
  You live in Bangalore!
{{ else }}
  Where do you live?
{{ end }}


Here is a link for you to click that will be tracked.
<a href="{{ TrackLink "https://google.com" }}">Google</a>

```

The above example uses an `if` condition to show one of two messages depending on the value of a subscriber attribute. Many such dynamic expressions are possible with Go templating expressions.

## System templates
System templates are used for rendering public user-facing pages such as the subscription management page, and in automatically generated system e-mails such as the opt-in confirmation e-mail. These are bundled into listnun but can be customized by copying the [static directory](https://github.com/nerd-zero/listnun/tree/master/static) locally, and passing its path to listnun with the `./listnun --static-dir=your/custom/path` flag.

You can fetch the static files with:<br>
`mkdir -p /home/ubuntu/listnun/static ; wget -O - https://github.com/nerd-zero/listnun/archive/master.tar.gz | tar xz -C /home/ubuntu/listnun/static --strip=2 "listnun-master/static"`

With Docker, mount your copy into the container and pass `--static-dir` in the `command:`. Copy the static files from the same version you run, since listnun's public pages differ from listmonk's.


### Public pages

| /static/public/        |                                                          |
|------------------------|--------------------------------------------------------------------|
| `index.html`             | Base template with the header and footer that all pages use.        |
| `home.html`              | Landing page on the root domain with the login button.              |
| `message.html`           | Generic success / failure message page.                             |
| `optin.html`             | Opt-in confirmation page.                                           |
| `subscription.html`      | Subscription management page with options for data export and wipe. |
| `subscription-form.html` | List selection and subscription form page.                          |


To edit the appearance of the public pages using CSS and Javascript, head to Settings > Appearance > Public:

![image](https://user-images.githubusercontent.com/55474996/153739792-93074af6-d1dd-40aa-8cde-c02ea4bbb67b.png)



### Opt-in confirmation e-mail

To change the wording of the opt-in confirmation e-mail, you don't need to edit any files: go to **Settings › Workspace › Confirmation email** and set the subject, heading, message or button. Empty fields use the standard wording. The text is plain, and can use `{first_name}`, `{name}`, `{email}` and `{site_name}`.

To design the whole e-mail, create a template under **Campaigns › Templates**, choose **Confirmation email**, and make it in the HTML or visual editor. Then pick **Use for confirmation emails** in the template's menu. It has its own subject, and can use:

| Expression                                 | Description                                                                             |
|--------------------------------------------|-----------------------------------------------------------------------------------------|
| `{{ OptinURL }}`                           | The link people confirm with. Required: a template that doesn't show it can't be saved. |
| `{{ .Subscriber.* }}`                      | The subscriber's fields, as in campaigns.                                               |
| `{{ .ListNames }}`                         | The lists to confirm, separated by commas. Private lists aren't named.                  |
| `{{ range .Lists }}{{ .Name }}{{ end }}`   | The same lists, one by one.                                                             |
| `{{ .SiteName }}`                          | The workspace's name.                                                                   |
| `{{ template "brand-logo" . }}`            | The logo from **Developers › Email branding**.                                          |
| `{{ UnsubscribeURL }}`, `{{ ManageURL }}`  | Links to unsubscribe and to manage preferences.                                         |

Tracking tags such as `{{ TrackView }}` don't work in it. If a template fails when an e-mail is sent, the standard e-mail goes out instead and the error is logged.

To change the standard e-mail for a whole install, edit `subscriber-optin.html` as described below. A copy made before this setting was added keeps its own body text; only the subject from Settings applies to it.

### System e-mails

| /static/email-templates/         |                                                                                                                                    |
|----------------------------------|------------------------------------------------------------------------------------------------------------------------------------|
| `base.html`                      | Base template with the header and footer that all system generated e-mails use.                                               |
| `campaign-status.html`           | E-mail notification that is sent to admins on campaign start, completion etc.                                                      |
| `import-status.html`             | E-mail notification that is sent to admins on finish of an import job.                                                             |
| `subscriber-data.html`           | E-mail that is sent to subscribers when they request a full dump of their private data.                                            |
| `subscriber-optin.html`          | Automatic opt-in confirmation e-mail that is sent to an unconfirmed subscriber when they are added.                                |
| `subscriber-optin-campaign.html` | E-mail content that's inserted into a campaign body when starting an opt-in campaign from the lists page.                          |
| `default.tpl`                    | Default campaign template that is created in **Campaigns › Templates** when listnun is first installed. This is not used after that. |

!!! info
    To turn system e-mail templates to plaintext, remove `<!doctype html>` from base.html and remove all HTML tags from the templates while retaining the Go templating code.
