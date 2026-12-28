<script setup lang="ts">
import { nextTick, onMounted, reactive, ref } from "vue";
import { KeyRound, Link2, UserCircle } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Badge from "@/components/ui/Badge.vue";
import Button from "@/components/ui/Button.vue";
import Field from "@/components/ui/Field.vue";
import Input from "@/components/ui/Input.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError, isMockMode } from "@/lib/api";
import { loadGoogleIdentity } from "@/lib/google";
import type { AuthUser } from "@/lib/types";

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
      locale: "id",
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
    toast.success("Akun Google berhasil terhubung.");
  } catch (err) {
    googleError.value = err instanceof ApiError ? err.message : "Gagal menghubungkan akun Google.";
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
    toast.success("Profil akun berhasil diperbarui.");
  } catch (err) {
    profileError.value = err instanceof ApiError ? err.message : "Gagal menyimpan profil.";
  } finally {
    savingProfile.value = false;
  }
}

async function changePassword() {
  passwordError.value = "";
  if (passwords.newPassword.length < 8) {
    passwordError.value = "Password baru minimal 8 karakter.";
    return;
  }
  if (passwords.newPassword !== passwords.confirmPassword) {
    passwordError.value = "Konfirmasi password tidak cocok.";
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
    toast.success("Password berhasil diubah.");
  } catch (err) {
    passwordError.value = err instanceof ApiError ? err.message : "Gagal mengubah password.";
  } finally {
    savingPassword.value = false;
  }
}

onMounted(loadMe);
</script>

<template>
  <div class="space-y-6 max-w-3xl">
    <div>
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">Akun Saya</h1>
      <p class="text-sm text-muted-foreground">
        Kelola informasi profil pribadi dan keamanan kata sandi Anda.
      </p>
    </div>

    <!-- Profile Card -->
    <section class="rounded-lg border border-border bg-card p-6 shadow-2xs space-y-5">
      <div class="flex items-center gap-3 border-b border-border pb-4">
        <div
          class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-primary-soft text-primary"
        >
          <UserCircle class="h-5 w-5" />
        </div>
        <div>
          <h2 class="font-semibold text-foreground">Informasi Profil</h2>
          <p class="text-xs text-muted-foreground">
            Peran aktif: <span class="uppercase font-medium">{{ auth.activeRole ?? "—" }}</span>
          </p>
        </div>
      </div>

      <Alert v-if="profileError" variant="destructive">
        {{ profileError }}
      </Alert>

      <form class="grid grid-cols-1 gap-4 sm:grid-cols-2" @submit.prevent="saveProfile">
        <Field v-slot="{ id }" label="Nama Lengkap" class="sm:col-span-2">
          <Input :id="id" v-model="profile.fullName" required :disabled="loadingProfile" />
        </Field>

        <Field v-slot="{ id }" label="Username">
          <Input :id="id" v-model="profile.username" required :disabled="loadingProfile" />
        </Field>

        <Field v-slot="{ id }" label="No. HP / WhatsApp">
          <Input
            :id="id"
            v-model="profile.phone"
            placeholder="0812..."
            :disabled="loadingProfile"
          />
        </Field>

        <Field v-slot="{ id }" label="Email" class="sm:col-span-2">
          <Input
            :id="id"
            v-model="profile.email"
            type="email"
            required
            :disabled="loadingProfile"
          />
        </Field>

        <div class="sm:col-span-2 flex justify-end pt-1">
          <Button type="submit" :disabled="savingProfile || loadingProfile">
            {{ savingProfile ? "Menyimpan..." : "Simpan Profil" }}
          </Button>
        </div>
      </form>
    </section>

    <!-- Google Sign-In Sync Card -->
    <section class="rounded-lg border border-border bg-card p-6 shadow-2xs space-y-5">
      <div class="flex items-center justify-between gap-3 border-b border-border pb-4">
        <div class="flex items-center gap-3">
          <div
            class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-muted text-foreground"
          >
            <Link2 class="h-5 w-5" />
          </div>
          <div>
            <h2 class="font-semibold text-foreground">Login dengan Google</h2>
            <p class="text-xs text-muted-foreground">
              Hubungkan akun Google Anda agar dapat masuk dengan satu klik.
            </p>
          </div>
        </div>
        <Badge :variant="googleLinked ? 'default' : 'muted'">
          {{ googleLinked ? "Terhubung" : "Belum terhubung" }}
        </Badge>
      </div>

      <Alert v-if="googleError" variant="destructive">
        {{ googleError }}
      </Alert>

      <p v-if="googleLinked" class="text-sm text-muted-foreground">
        Akun Anda telah tersinkronisasi dengan Google. Anda dapat langsung menggunakan tombol
        <span class="font-medium text-foreground">Masuk dengan Google</span> saat login.
      </p>

      <div v-else class="space-y-3">
        <p v-if="!googleClientId" class="text-sm text-muted-foreground">
          Login dengan Google belum diaktifkan pada server ini.
        </p>
        <div v-else ref="googleButtonEl" class="flex justify-start" />
      </div>
    </section>

    <!-- Password Card -->
    <section class="rounded-lg border border-border bg-card p-6 shadow-2xs space-y-5">
      <div class="flex items-center gap-3 border-b border-border pb-4">
        <div
          class="inline-flex h-10 w-10 items-center justify-center rounded-sm bg-muted text-foreground"
        >
          <KeyRound class="h-5 w-5" />
        </div>
        <div>
          <h2 class="font-semibold text-foreground">Ubah Password</h2>
          <p class="text-xs text-muted-foreground">Minimal 8 karakter untuk keamanan akun Anda.</p>
        </div>
      </div>

      <Alert v-if="passwordError" variant="destructive">
        {{ passwordError }}
      </Alert>

      <form class="space-y-4" @submit.prevent="changePassword">
        <Field v-slot="{ id }" label="Password Saat Ini">
          <PasswordInput :id="id" v-model="passwords.currentPassword" required />
        </Field>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <Field v-slot="{ id }" label="Password Baru">
            <PasswordInput :id="id" v-model="passwords.newPassword" required />
          </Field>
          <Field v-slot="{ id }" label="Konfirmasi Password Baru">
            <PasswordInput :id="id" v-model="passwords.confirmPassword" required />
          </Field>
        </div>

        <div class="flex justify-end pt-1">
          <Button type="submit" variant="outline" :disabled="savingPassword">
            {{ savingPassword ? "Memproses..." : "Perbarui Password" }}
          </Button>
        </div>
      </form>
    </section>
  </div>
</template>
