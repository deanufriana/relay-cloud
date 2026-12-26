<script setup lang="ts">
import { onMounted, reactive, ref } from "vue";
import { KeyRound, UserCircle } from "@lucide/vue";
import Button from "@/components/ui/Button.vue";
import Input from "@/components/ui/Input.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
import { useAuthStore } from "@/stores/auth";
import { useToastStore } from "@/stores/toast";
import { ApiError } from "@/lib/api";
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
    }
  } catch {
    // fallback to locally cached user
  } finally {
    loadingProfile.value = false;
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

      <div
        v-if="profileError"
        role="alert"
        class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
      >
        {{ profileError }}
      </div>

      <form class="grid grid-cols-1 gap-4 sm:grid-cols-2" @submit.prevent="saveProfile">
        <div class="space-y-1.5 sm:col-span-2">
          <label for="acc-name" class="text-xs font-medium text-foreground">Nama Lengkap</label>
          <Input id="acc-name" v-model="profile.fullName" required :disabled="loadingProfile" />
        </div>

        <div class="space-y-1.5">
          <label for="acc-username" class="text-xs font-medium text-foreground">Username</label>
          <Input id="acc-username" v-model="profile.username" required :disabled="loadingProfile" />
        </div>

        <div class="space-y-1.5">
          <label for="acc-phone" class="text-xs font-medium text-foreground"
            >No. HP / WhatsApp</label
          >
          <Input
            id="acc-phone"
            v-model="profile.phone"
            placeholder="0812..."
            :disabled="loadingProfile"
          />
        </div>

        <div class="space-y-1.5 sm:col-span-2">
          <label for="acc-email" class="text-xs font-medium text-foreground">Email</label>
          <Input
            id="acc-email"
            v-model="profile.email"
            type="email"
            required
            :disabled="loadingProfile"
          />
        </div>

        <div class="sm:col-span-2 flex justify-end pt-1">
          <Button type="submit" :disabled="savingProfile || loadingProfile">
            {{ savingProfile ? "Menyimpan..." : "Simpan Profil" }}
          </Button>
        </div>
      </form>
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

      <div
        v-if="passwordError"
        role="alert"
        class="rounded-sm border border-destructive/30 bg-destructive/10 px-3 py-2 text-sm text-destructive"
      >
        {{ passwordError }}
      </div>

      <form class="space-y-4" @submit.prevent="changePassword">
        <div class="space-y-1.5">
          <label for="pwd-current" class="text-xs font-medium text-foreground"
            >Password Saat Ini</label
          >
          <PasswordInput id="pwd-current" v-model="passwords.currentPassword" required />
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div class="space-y-1.5">
            <label for="pwd-new" class="text-xs font-medium text-foreground">Password Baru</label>
            <PasswordInput id="pwd-new" v-model="passwords.newPassword" required />
          </div>
          <div class="space-y-1.5">
            <label for="pwd-confirm" class="text-xs font-medium text-foreground"
              >Konfirmasi Password Baru</label
            >
            <PasswordInput id="pwd-confirm" v-model="passwords.confirmPassword" required />
          </div>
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
