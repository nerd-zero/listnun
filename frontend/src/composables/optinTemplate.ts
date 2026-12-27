// What a new confirmation (double opt-in) email template starts from, and
// what it can use. The server (cmd/optin_template.go) fills in the tags.

export const OPTIN_TAG = '{{ OptinURL }}';

// The ones most useful in the visual editor's text blocks.
export const OPTIN_TEXT_TAGS = '{{ .Subscriber.FirstName }}, {{ .ListNames }}, {{ .SiteName }}';

export const OPTIN_SUBJECT = 'Confirm your subscription';

export const OPTIN_VARIABLES = [
  { code: OPTIN_TAG, label: 'templates.optin.var.optin' },
  { code: '{{ .Subscriber.FirstName }}', label: 'templates.optin.var.firstName' },
  { code: '{{ .Subscriber.Name }}', label: 'templates.var.name' },
  { code: '{{ .Subscriber.Email }}', label: 'templates.var.email' },
  { code: '{{ .Subscriber.Attribs.city }}', label: 'templates.var.attrib' },
  { code: '{{ .ListNames }}', label: 'templates.optin.var.listNames' },
  { code: '{{ range .Lists }}{{ .Name }}{{ end }}', label: 'templates.optin.var.lists' },
  { code: '{{ .SiteName }}', label: 'templates.optin.var.siteName' },
  { code: '{{ template "brand-logo" . }}', label: 'templates.optin.var.logo' },
  { code: '{{ UnsubscribeURL }}', label: 'templates.var.unsubscribe' },
  { code: '{{ ManageURL }}', label: 'templates.var.manage' },
];

export const OPTIN_STARTER_HTML = `<!doctype html>
<html>
  <body style="margin:0;background:#f4f4f4;font-family:Helvetica,Arial,sans-serif;">
    <table role="presentation" width="100%" cellpadding="0" cellspacing="0">
      <tr><td align="center" style="padding:24px 12px;">
        <table role="presentation" width="100%" style="max-width:600px;background:#ffffff;">
          <tr><td style="padding:32px;color:#222;font-size:15px;line-height:1.6;">
            {{ template "brand-logo" . }}
            <h1 style="margin:0 0 16px;font-size:22px;">Confirm your subscription</h1>
            <p>Hi {{ .Subscriber.FirstName }},</p>
            <p>Please confirm that you want emails from {{ .SiteName }}:</p>
            <ul>
              {{ range .Lists }}<li>{{ .Name }}</li>{{ end }}
            </ul>
            <p style="margin:24px 0;">
              <a href="{{ OptinURL }}" style="display:inline-block;padding:12px 28px;background:#1b1e24;color:#ffffff;text-decoration:none;border-radius:4px;font-weight:bold;">Confirm subscription</a>
            </p>
            <p>If you didn't sign up, ignore this email.</p>
          </td></tr>
        </table>
        <p style="font-size:12px;color:#777;">
          <a href="{{ UnsubscribeURL }}" style="color:#777;">Unsubscribe</a>
        </p>
      </td></tr>
    </table>
  </body>
</html>
`;

const pad = (top: number, bottom: number) => ({
  top, bottom, left: 24, right: 24,
});

// The same email as blocks for the visual editor.
export const OPTIN_STARTER_VISUAL = JSON.stringify({
  root: {
    type: 'EmailLayout',
    data: {
      backdropColor: '#F5F5F5',
      canvasColor: '#FFFFFF',
      textColor: '#262626',
      fontFamily: 'MODERN_SANS',
      childrenIds: ['optin-heading', 'optin-text', 'optin-button', 'optin-footer'],
    },
  },
  'optin-heading': {
    type: 'Heading',
    data: { props: { text: 'Confirm your subscription', level: 'h2' }, style: { padding: pad(24, 8) } },
  },
  'optin-text': {
    type: 'Text',
    data: {
      props: {
        markdown: true,
        text: 'Hi {{ .Subscriber.FirstName }},\n\nPlease confirm that you want emails from {{ .SiteName }}: {{ .ListNames }}.',
      },
      style: { fontWeight: 'normal', padding: pad(8, 8) },
    },
  },
  'optin-button': {
    type: 'Button',
    data: {
      props: { text: 'Confirm subscription', url: OPTIN_TAG, buttonBackgroundColor: '#1b1e24' },
      style: { padding: pad(16, 24) },
    },
  },
  'optin-footer': {
    type: 'Text',
    data: {
      props: {
        markdown: true,
        text: 'If you didn\'t sign up, ignore this email. <a href="{{ UnsubscribeURL }}" style="color: #888;">Unsubscribe</a>',
      },
      style: {
        fontSize: 12, fontWeight: 'normal', textAlign: 'center', backgroundColor: '#F5F5F5', padding: pad(16, 16),
      },
    },
  },
});

// Whether a template has the link people confirm with. The server also
// checks that it shows in the finished email.
export function hasOptinLink(src: string | null | undefined): boolean {
  return /\{\{-?\s*OptinURL\b/.test(String(src || ''));
}
