<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import Alert from "@/components/ui/Alert.vue";
import Badge from "@/components/ui/Badge.vue";
import Button from "@/components/ui/Button.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError, isMockMode } from "@/lib/api";
import { loadGoogleIdentity } from "@/lib/google";
import type { AuthUser } from "@/lib/types";

const { t, locale } = useI18n();
const auth = useAuthStore();
const toast = useToastStore();

const loadingProfile = ref(false);
const savingProfile = ref(false);
const profileError = ref("");

const profile = reactive({
  fullName: auth.user?.fullName ?? "",
  username: auth.user?.username ?? "",
  email: auth.user?.email ?? "",
  phone: auth.user?.phone ?? "",
});

const savingPassword = ref(false);
const passwordError = ref("");
const passwords = reactive({
  currentPassword: "",
  newPassword: "",
  confirmPassword: "",
});

const googleLinked = ref(Boolean(auth.user?.googleLinked));
const googleClientId = ref("");
const googleButtonEl = ref<HTMLElement | null>(null);
const googleError = ref("");

const avatarBroken = ref(false);
const userAvatarUrl = computed(() => {
  const url = auth.user?.avatarUrl?.trim();
  return url && !avatarBroken.value ? url : "";
});
const userInitials = computed(() => {
  const name = auth.user?.fullName?.trim();
  if (!name) return "RP";
  return name
    .split(/\s+/)
    .slice(0, 2)
    .map((p) => p[0]?.toUpperCase() ?? "")
    .join("");
});
watch(
  () => auth.user?.avatarUrl,
  () => {
    avatarBroken.value = false;
  },
);

async function renderGoogleButton() {
  if (isMockMode || googleLinked.value || !googleClientId.value) return;
  await nextTick();
  if (!googleButtonEl.value) return;
  try {
    const accounts = await loadGoogleIdentity();
    accounts.id.initialize({
      client_id: googleClientId.value,
      callback: (res) => {
        if (res.credential) {
          void linkGoogle(res.credential);
        }
      },
    });
    googleButtonEl.value.innerHTML = "";
    accounts.id.renderButton(googleButtonEl.value, {
      theme: "outline",
      size: "large",
      text: "continue_with",
      shape: "rectangular",
      width: Math.min(320, googleButtonEl.value.clientWidth || 280),
      locale: locale.value === "en" ? "en" : "id",
    });
  } catch {
    googleClientId.value = "";
  }
}

async function linkGoogle(idToken: string) {
  googleError.value = "";
  try {
    const updated = await auth.api<AuthUser>("/auth/google/link", {
      method: "POST",
      body: { idToken },
    });
    googleLinked.value = Boolean(updated.googleLinked ?? true);
    auth.updateUser({
      googleLinked: googleLinked.value,
      avatarUrl: updated.avatarUrl ?? auth.user?.avatarUrl,
    });
    toast.success(t("owner.account.google.linkSuccess"));
  } catch (err) {
    googleError.value = err instanceof ApiError ? err.message : t("owner.account.google.linkError");
  }
}

async function loadMe() {
  loadingProfile.value = true;
  try {
    const res = await auth.api<{ user?: AuthUser }>("/auth/me");
    const u = res.user ?? auth.user;
    if (u) {
      profile.fullName = u.fullName;
      profile.username = u.username;
      profile.email = u.email;
      profile.phone = u.phone ?? "";
      googleLinked.value = Boolean(u.googleLinked);
      auth.updateUser({ googleLinked: googleLinked.value });
    }
  } catch {
    // fallback to locally cached user
  } finally {
    loadingProfile.value = false;
  }

  if (!isMockMode) {
    const cfg = await auth.fetchAuthConfig();
    const envClientId = (import.meta.env.VITE_GOOGLE_CLIENT_ID as string | undefined)?.trim() ?? "";
    googleClientId.value = cfg.googleClientId || envClientId;
    await renderGoogleButton();
  }
}

async function saveProfile() {
  if (!auth.user) return;
  savingProfile.value = true;
  profileError.value = "";
  try {
    const updated = await auth.api<AuthUser>(`/users/${auth.user.id}`, {
      method: "PATCH",
      body: {
        fullName: profile.fullName.trim(),
        username: profile.username.trim(),
        email: profile.email.trim(),
        phone: profile.phone.trim(),
      },
    });
    auth.updateUser({
      fullName: updated.fullName ?? profile.fullName.trim(),
      username: updated.username ?? profile.username.trim(),
      email: updated.email ?? profile.email.trim(),
      phone: updated.phone ?? profile.phone.trim(),
    });
    toast.success(t("owner.account.profile.saveSuccess"));
  } catch (err) {
    profileError.value =
      err instanceof ApiError ? err.message : t("owner.account.profile.saveError");
  } finally {
    savingProfile.value = false;
  }
}

async function changePassword() {
  passwordError.value = "";
  if (passwords.newPassword.length < 8) {
    passwordError.value = t("owner.account.password.minLengthError");
    return;
  }
  if (passwords.newPassword !== passwords.confirmPassword) {
    passwordError.value = t("owner.account.password.mismatchError");
    return;
  }
  savingPassword.value = true;
  try {
    await auth.api("/auth/change-password", {
      method: "POST",
      body: {
        currentPassword: passwords.currentPassword,
        newPassword: passwords.newPassword,
      },
    });
    passwords.currentPassword = "";
    passwords.newPassword = "";
    passwords.confirmPassword = "";
    toast.success(t("owner.account.password.success"));
  } catch (err) {
    passwordError.value = err instanceof ApiError ? err.message : t("owner.account.password.error");
  } finally {
    savingPassword.value = false;
  }
}

watch(locale, () => {
  void renderGoogleButton();
});

onMounted(loadMe);
</script>

<template>
  <div class="flex flex-col gap-6 max-w-4xl">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">
        {{ t("owner.account.title") }}
      </h1>
      <p class="text-sm text-muted-foreground">
        {{ t("owner.account.subtitle") }}
      </p>
    </div>

    <!-- Profile Card -->
    <form @submit.prevent="saveProfile">
      <Card>
        <CardHeader class="flex-row items-center gap-3">
          <div
            class="flex size-9 shrink-0 items-center justify-center overflow-hidden rounded-sm bg-muted text-xs font-semibold text-foreground"
          >
            <img
              v-if="userAvatarUrl"
              :src="userAvatarUrl"
              :alt="auth.user?.fullName || t('common.ownerNav.avatarAlt')"
              referrerpolicy="no-referrer"
              class="size-full object-cover"
              @error="avatarBroken = true"
            />
            <span v-else>{{ userInitials }}</span>
          </div>
          <div class="flex flex-col gap-1 min-w-0">
            <CardTitle>{{ t("owner.account.profile.title") }}</CardTitle>
            <CardDescription>
              {{ t("owner.account.profile.activeRole") }}
              <span class="uppercase font-medium text-foreground">{{
                auth.activeRole ?? "—"
              }}</span>
            </CardDescription>
          </div>
        </CardHeader>
        <Separator />
        <CardContent class="flex flex-col gap-4">
          <Alert v-if="profileError" variant="destructive">
            {{ profileError }}
          </Alert>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Field
              v-slot="{ id }"
              :label="t('owner.account.profile.fullNameLabel')"
              class="sm:col-span-2"
            >
              <Input :id="id" v-model="profile.fullName" required :disabled="loadingProfile" />
            </Field>

            <Field v-slot="{ id }" :label="t('owner.account.profile.usernameLabel')">
              <Input :id="id" v-model="profile.username" required :disabled="loadingProfile" />
            </Field>

            <Field v-slot="{ id }" :label="t('owner.account.profile.phoneLabel')">
              <Input
                :id="id"
                v-model="profile.phone"
                :placeholder="t('owner.account.profile.phonePlaceholder')"
                :disabled="loadingProfile"
              />
            </Field>

            <Field
              v-slot="{ id }"
              :label="t('owner.account.profile.emailLabel')"
              class="sm:col-span-2"
            >
              <Input
                :id="id"
                v-model="profile.email"
                type="email"
                required
                :disabled="loadingProfile"
              />
            </Field>
          </div>
        </CardContent>
        <CardFooter class="justify-end">
          <Button type="submit" :disabled="savingProfile || loadingProfile">
            {{
              savingProfile ? t("owner.account.profile.saving") : t("owner.account.profile.save")
            }}
          </Button>
        </CardFooter>
      </Card>
    </form>

    <!-- Google Sign-In Sync Card -->
    <Card>
      <CardHeader class="flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
        <div class="flex flex-col gap-1">
          <CardTitle>{{ t("owner.account.google.title") }}</CardTitle>
          <CardDescription>{{ t("owner.account.google.subtitle") }}</CardDescription>
        </div>
        <Badge :variant="googleLinked ? 'default' : 'muted'" class="self-start sm:self-center">
          {{
            googleLinked ? t("owner.account.google.linked") : t("owner.account.google.notLinked")
          }}
        </Badge>
      </CardHeader>
      <Separator />
      <CardContent class="flex flex-col gap-3">
        <Alert v-if="googleError" variant="destructive">
          {{ googleError }}
        </Alert>

        <p v-if="googleLinked" class="text-sm text-muted-foreground">
          {{ t("owner.account.google.linkedTextPrefix") }}
          <span class="font-medium text-foreground">{{
            t("owner.account.google.linkedTextBold")
          }}</span>
          {{ t("owner.account.google.linkedTextSuffix") }}
        </p>

        <div v-else class="flex flex-col gap-3">
          <p v-if="!googleClientId" class="text-sm text-muted-foreground">
            {{ t("owner.account.google.notEnabled") }}
          </p>
          <div v-else ref="googleButtonEl" class="flex justify-start" />
        </div>
      </CardContent>
    </Card>

    <!-- Password Card -->
    <form @submit.prevent="changePassword">
      <Card>
        <CardHeader>
          <CardTitle>{{ t("owner.account.password.title") }}</CardTitle>
          <CardDescription>{{ t("owner.account.password.subtitle") }}</CardDescription>
        </CardHeader>
        <Separator />
        <CardContent class="flex flex-col gap-4">
          <Alert v-if="passwordError" variant="destructive">
            {{ passwordError }}
          </Alert>

          <Field v-slot="{ id }" :label="t('owner.account.password.currentLabel')">
            <PasswordInput :id="id" v-model="passwords.currentPassword" required />
          </Field>

          <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
            <Field v-slot="{ id }" :label="t('owner.account.password.newLabel')">
              <PasswordInput :id="id" v-model="passwords.newPassword" required />
            </Field>
            <Field v-slot="{ id }" :label="t('owner.account.password.confirmLabel')">
              <PasswordInput :id="id" v-model="passwords.confirmPassword" required />
            </Field>
          </div>
        </CardContent>
        <CardFooter class="justify-end">
          <Button type="submit" variant="outline" :disabled="savingPassword">
            {{
              savingPassword
                ? t("owner.account.password.processing")
                : t("owner.account.password.submit")
            }}
          </Button>
        </CardFooter>
      </Card>
    </form>
  </div>
</template>
