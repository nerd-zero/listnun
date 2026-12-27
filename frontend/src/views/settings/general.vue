<template>
  <div class="set-cards">
    <set-card :title="$t('settings.ws.organisation')">
      <set-row :label="$t('settings.ws.name')" :help="$t('settings.ws.nameHelp')" label-for="set-site-name">
        <PvInputText id="set-site-name" v-model="data['app.site_name']" name="app.site_name" :maxlength="300" required />
      </set-row>
      <set-row :label="$t('settings.ws.sender')" :help="$t('settings.ws.senderHelp')" label-for="set-from">
        <PvInputText
          id="set-from"
          v-model="data['app.from_email']"
          name="app.from_email"
          placeholder="Acme <news@acme.example>"
          pattern="((.+?)\s)?<(.+?)@(.+?)>"
          :maxlength="300"
        />
      </set-row>
      <set-row v-if="serverConfig.root_url_editable" :label="$t('settings.general.rootURL')" :help="$t('settings.ws.rootURLHelp')" label-for="set-root-url">
        <PvInputText
          id="set-root-url"
          v-model="data['app.root_url']"
          name="app.root_url"
          class="ln-mono"
          type="url"
          pattern="https?://.+"
          placeholder="https://mailing.example.com"
          :maxlength="300"
          required
        />
        <template v-if="isLocalRootURL" #note>{{ $t('settings.ws.rootURLLocal') }}</template>
      </set-row>
      <!-- With multi-tenancy it's set by the platform from the workspace's
           subdomain or custom domain, so it's shown, not edited, here. -->
      <set-row v-else :label="$t('settings.ws.address')" :help="$t('settings.ws.addressHelp')">
        <PvInputText :model-value="data['app.root_url']" class="ln-mono" readonly :aria-label="$t('settings.ws.address')" />
      </set-row>
    </set-card>

    <set-card :title="$t('settings.ws.notifications')">
      <set-row :label="$t('settings.ws.notify')" :help="$t('settings.ws.notifyHelp')">
        <PvAutoComplete
          v-model="data['app.notify_emails']"
          name="app.notify_emails"
          :typeahead="false"
          :suggestions="[]"
          multiple
          placeholder="you@yoursite.com"
          :aria-label="$t('settings.ws.notify')"
          @before-add="(v) => v.match(/(.+?)@(.+?)/)"
        />
      </set-row>
    </set-card>

    <set-card :title="$t('settings.ws.publicPages')" :help="$t('settings.ws.publicPagesHelp')">
      <set-row :label="$t('settings.ws.formPage')" help="/subscription/form" toggle>
        <PvToggleSwitch v-model="data['app.enable_public_subscription_page']" name="app.enable_public_subscription_page" :aria-label="$t('settings.ws.formPage')" />
      </set-row>
      <set-row :label="$t('settings.ws.archive')" help="/archive" toggle>
        <PvToggleSwitch v-model="data['app.enable_public_archive']" name="app.enable_public_archive" :aria-label="$t('settings.ws.archive')" />
      </set-row>
      <set-row :label="$t('settings.ws.optinNow')" :help="$t('settings.ws.optinNowHelp')" toggle>
        <PvToggleSwitch v-model="data['app.send_optin_confirmation']" name="app.send_optin_confirmation" :aria-label="$t('settings.ws.optinNow')" />
      </set-row>
    </set-card>

    <set-card :title="$t('settings.optinEmail.title')" :help="optinTemplate ? $t('settings.optinEmail.helpOwn') : $t('settings.optinEmail.help')" collapsible :summary="optinSummary">
      <set-row :label="$t('settings.optinEmail.design')" :help="optinTemplate ? $t('settings.optinEmail.designOwnHelp') : $t('settings.optinEmail.designHelp')">
        <span class="set-optin-design">
          <span>{{ optinTemplate ? optinTemplate.name : $t('settings.optinEmail.standard') }}</span>
          <router-link v-if="optinTemplate" :to="{ name: 'template', params: { id: String(optinTemplate.id) } }">{{ $t('templates.editTemplate') }}</router-link>
          <router-link v-else-if="$can('templates:manage')" :to="{ name: 'template', params: { id: 'new' }, query: { type: 'optin' } }">{{ $t('settings.optinEmail.create') }}</router-link>
        </span>
      </set-row>
      <template v-if="!optinTemplate">
        <set-row :label="$t('settings.optinEmail.subject')" label-for="set-optin-subject">
          <PvInputText id="set-optin-subject" v-model="data['app.optin_email'].subject" name="optin_subject" :placeholder="$t('subscribers.optinSubject')" :maxlength="200" />
        </set-row>
        <set-row :label="$t('settings.optinEmail.heading')" label-for="set-optin-heading">
          <PvInputText id="set-optin-heading" v-model="data['app.optin_email'].heading" name="optin_heading" :placeholder="$t('email.optin.confirmSubTitle')" :maxlength="200" />
        </set-row>
        <set-row :label="$t('settings.optinEmail.message')" :help="$t('settings.optinEmail.messageHelp')" label-for="set-optin-message" wide>
          <PvTextarea id="set-optin-message" v-model="data['app.optin_email'].message" name="optin_message" rows="6" :placeholder="defaultOptinMessage" :maxlength="5000" />
        </set-row>
        <set-row :label="$t('settings.optinEmail.button')" label-for="set-optin-button">
          <PvInputText id="set-optin-button" v-model="data['app.optin_email'].button" name="optin_button" :placeholder="$t('email.optin.confirmSub')" :maxlength="100" />
        </set-row>
        <p class="ln-small set-optin-tags">{{ $t('settings.optinEmail.tags') }} <code>{{ OPTIN_TAGS }}</code></p>
      </template>
    </set-card>

    <set-card :title="$t('settings.ws.advanced')" :help="$t('settings.ws.advancedHelp')" collapsible :summary="advancedSummary">
      <set-row :label="$t('settings.general.language')" label-for="set-lang">
        <PvSelect id="set-lang" v-model="data['app.lang']" name="app.lang" :options="langs" option-label="name" option-value="code" />
      </set-row>
      <set-row :label="$t('settings.ws.logo')" :help="$t('settings.ws.logoHelp')" label-for="set-logo">
        <PvInputText id="set-logo" v-model="data['app.logo_url']" name="app.logo_url" placeholder="https://…/logo.png" :maxlength="300" type="url" pattern="https?://.*" />
      </set-row>
      <set-row :label="$t('settings.ws.favicon')" label-for="set-favicon">
        <PvInputText id="set-favicon" v-model="data['app.favicon_url']" name="app.favicon_url" placeholder="https://…/favicon.png" :maxlength="300" type="url" pattern="https?://.*" />
      </set-row>
      <set-row :label="$t('settings.ws.optinPage')" :help="$t('settings.ws.optinPageHelp')" toggle>
        <PvToggleSwitch v-model="data['app.show_optin_page']" name="app.show_optin_page" :aria-label="$t('settings.ws.optinPage')" />
      </set-row>
      <set-row :label="$t('settings.ws.rssFull')" :help="$t('settings.ws.rssFullHelp')" toggle>
        <PvToggleSwitch v-model="data['app.enable_public_archive_rss_content']" name="app.enable_public_archive_rss_content" :aria-label="$t('settings.ws.rssFull')" />
      </set-row>
      <set-row :label="$t('settings.ws.updates')" toggle>
        <PvToggleSwitch v-model="data['app.check_updates']" name="app.check_updates" :aria-label="$t('settings.ws.updates')" />
      </set-row>
    </set-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { storeToRefs } from 'pinia';
import { useI18n } from 'vue-i18n';
import { useMainStore } from '@/store';
import { useGlobal } from '@/composables/useGlobal';
import { getTemplates as templatesApi } from '@/api/generated/endpoints/templates/templates';
import SetCard from '@/components/ui/SetCard.vue';
import SetRow from '@/components/ui/SetRow.vue';

// The settings object is the server's flat, dotted-key map.
type Loose = Record<string, any>; // eslint-disable-line @typescript-eslint/no-explicit-any

const props = defineProps<{ form?: Loose }>();
const data = props.form as Loose;
const { t } = useI18n();
const { serverConfig } = storeToRefs(useMainStore());
const langs = computed(() => ((serverConfig.value as Loose).langs || []) as Loose[]);

// The placeholders models.OptinEmail.Fill replaces.
const OPTIN_TAGS = '{first_name} {name} {email} {site_name}';

const defaultOptinMessage = computed(() => `${t('email.optin.confirmSubWelcome')} {first_name}\n\n${t('email.optin.confirmSubInfo')}`);

// The workspace's own confirmation email template, when it uses one: the
// wording above is then only the fallback.
const { $can } = useGlobal();
const optinTemplate = ref<Loose | null>(null);
onMounted(() => {
  if (!$can('templates:get')) return;
  templatesApi().listTemplates({ no_body: true }).then((list) => {
    optinTemplate.value = (list as unknown as Loose[]).find((x) => x.type === 'optin' && x.isDefault) || null;
  });
});

const optinWording = computed(() => (Object.values(data['app.optin_email']).some(Boolean)
  ? t('settings.optinEmail.custom') : t('settings.optinEmail.default')));
const optinSummary = computed(() => (optinTemplate.value
  ? t('settings.optinEmail.usesTemplate', { name: optinTemplate.value.name }) : optinWording.value));

// A new install's root URL is localhost, which no recipient can open.
const isLocalRootURL = computed(() => /^https?:\/\/(localhost|127\.|\[::1\])/i.test(data['app.root_url'] || ''));

// What the closed Advanced card says: the language, and whether a custom
// logo is set.
const advancedSummary = computed(() => {
  const lang = langs.value.find((l) => l.code === data['app.lang'])?.name || data['app.lang'];
  return data['app.logo_url'] ? t('settings.ws.summaryLogo', { lang }) : t('settings.ws.summary', { lang });
});
</script>

<style scoped lang="scss">
.set-optin-design { display: inline-flex; flex-wrap: wrap; gap: 6px 14px; align-items: baseline; }
.set-optin-tags { margin: 0; padding: 14px 20px; }
</style>
