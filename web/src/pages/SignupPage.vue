<script setup lang="ts">
import { reactive, ref } from "vue";
import { RouterLink } from "vue-router";
import { CheckCircle2, Download } from "lucide-vue-next";
import MarketingLayout from "@/layouts/MarketingLayout.vue";
import Button from "@/components/ui/Button.vue";
import Input from "@/components/ui/Input.vue";
import PasswordInput from "@/components/ui/PasswordInput.vue";
import { ApiError, publicApi } from "@/lib/api";
import type { AuthResult, RegisterRequest } from "@/lib/types";

const form = reactive({
  fullName: "",
  username: "",
  email: "",
  password: "",
  whatsapp: "",
  storeName: "",
  city: "",
  province: "",
});

const submitting = ref(false);
const globalError = ref("");
const fieldErrors = ref<Record<string, string>>({});
const created = ref<AuthResult | null>(null);

async function onSubmit() {
  globalError.value = "";
  fieldErrors.value = {};
  submitting.value = true;

  const payload: RegisterRequest = {
    store: {
      name: form.storeName.trim(),
      whatsapp: form.whatsapp.trim() || undefined,
      city: form.city.trim() || undefined,
      province: form.province.trim() || undefined,
      timezone: "Asia/Jakarta",
    },
    owner: {
      fullName: form.fullName.trim(),
      username: form.username.trim(),
      email: form.email.trim(),
      password: form.password,
    },
  };

  try {
    created.value = await publicApi<AuthResult>("/auth/register", {
      method: "POST",
      body: payload,
      idempotent: true,
    });
  } catch (err) {
    if (err instanceof ApiError) {
      globalError.value = err.message;
      fieldErrors.value = err.fieldErrorMap();
    } else {
      globalError.value = "Gagal menghubungi server. Coba beberapa saat lagi.";
    }
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <MarketingLayout>
    <section class="py-14 md:py-20 bg-background">
      <div class="mx-auto max-w-5xl px-4 md:px-6">
        <div class="grid grid-cols-1 gap-10 lg:grid-cols-12 items-start">
          <!-- Left Info Column -->
          <div class="lg:col-span-5 space-y-6">
            <div>
              <h1 class="text-3xl font-bold tracking-tight text-foreground">
                Aktifkan Uji Coba Gratis 30 Hari
              </h1>
              <p class="mt-3 text-sm leading-relaxed text-muted-foreground">
                Buat akun owner dan toko pertama Anda dalam hitungan detik. Tanpa kartu kredit, data
                sepenuhnya milik Anda.
              </p>
            </div>

            <ul class="space-y-3 text-sm text-foreground">
              <li class="flex items-start gap-2.5">
                <CheckCircle2 class="mt-0.5 h-4 w-4 shrink-0 text-emerald-700" />
                <span>1 toko pertama dengan akses Owner Web Console</span>
              </li>
              <li class="flex items-start gap-2.5">
                <CheckCircle2 class="mt-0.5 h-4 w-4 shrink-0 text-emerald-700" />
                <span>Aplikasi desktop kasir Windows, macOS, dan Linux</span>
              </li>
              <li class="flex items-start gap-2.5">
                <CheckCircle2 class="mt-0.5 h-4 w-4 shrink-0 text-emerald-700" />
                <span>Bisa tetap berjualan offline kapan pun internet mati</span>
              </li>
            </ul>
          </div>

          <!-- Right Form Card -->
          <div class="lg:col-span-7">
            <div
              v-if="created"
              class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-sm space-y-5"
            >
              <div
                class="inline-flex h-11 w-11 items-center justify-center rounded-full bg-emerald-700 text-white"
              >
                <CheckCircle2 class="h-6 w-6" />
              </div>
              <div class="space-y-1">
                <h2 class="text-xl font-bold text-foreground">Toko Anda siap digunakan!</h2>
                <p class="text-sm text-muted-foreground">
                  Akun owner
                  <span class="font-medium text-foreground">{{ created.user.fullName }}</span> dan
                  toko
                  <span class="font-medium text-foreground">{{ created.stores[0]?.name }}</span>
                  telah berhasil dibuat dengan masa uji coba 30 hari.
                </p>
              </div>
              <div class="flex flex-col sm:flex-row gap-3 pt-2">
                <RouterLink to="/login" class="flex-1">
                  <Button class="w-full" size="lg">Masuk Owner Console</Button>
                </RouterLink>
                <RouterLink to="/download" class="flex-1">
                  <Button variant="outline" class="w-full" size="lg">
                    <Download class="h-4 w-4" />
                    Unduh Aplikasi Kasir
                  </Button>
                </RouterLink>
              </div>
            </div>

            <form
              v-else
              class="rounded-xl border border-border bg-card p-6 md:p-8 shadow-sm space-y-5"
              @submit.prevent="onSubmit"
            >
              <div
                v-if="globalError"
                role="alert"
                class="rounded-sm border border-destructive/30 bg-destructive/10 px-3.5 py-2.5 text-sm text-destructive"
              >
                {{ globalError }}
              </div>

              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div class="space-y-1.5 sm:col-span-2">
                  <label for="fullName" class="text-xs font-medium text-foreground"
                    >Nama Owner *</label
                  >
                  <Input
                    id="fullName"
                    v-model="form.fullName"
                    placeholder="Budi Santoso"
                    required
                    autocomplete="name"
                  />
                  <p v-if="fieldErrors['owner.fullName']" class="text-xs text-destructive">
                    {{ fieldErrors["owner.fullName"] }}
                  </p>
                </div>

                <div class="space-y-1.5">
                  <label for="username" class="text-xs font-medium text-foreground"
                    >Username *</label
                  >
                  <Input
                    id="username"
                    v-model="form.username"
                    placeholder="budisantoso"
                    required
                    autocomplete="username"
                  />
                  <p v-if="fieldErrors['owner.username']" class="text-xs text-destructive">
                    {{ fieldErrors["owner.username"] }}
                  </p>
                </div>

                <div class="space-y-1.5">
                  <label for="email" class="text-xs font-medium text-foreground">Email *</label>
                  <Input
                    id="email"
                    v-model="form.email"
                    type="email"
                    placeholder="budi@toko.id"
                    required
                    autocomplete="email"
                  />
                  <p v-if="fieldErrors['owner.email']" class="text-xs text-destructive">
                    {{ fieldErrors["owner.email"] }}
                  </p>
                </div>

                <div class="space-y-1.5 sm:col-span-2">
                  <label for="password" class="text-xs font-medium text-foreground"
                    >Password *</label
                  >
                  <PasswordInput
                    id="password"
                    v-model="form.password"
                    placeholder="Minimal 8 karakter"
                    required
                    autocomplete="new-password"
                  />
                  <p
                    v-if="form.password.length > 0"
                    :class="[
                      'text-[11px]',
                      form.password.length >= 8 ? 'text-emerald-700' : 'text-muted-foreground',
                    ]"
                  >
                    {{
                      form.password.length >= 8
                        ? "✓ Panjang password sudah memenuhi minimal 8 karakter"
                        : `${form.password.length}/8 karakter`
                    }}
                  </p>
                  <p v-if="fieldErrors['owner.password']" class="text-xs text-destructive">
                    {{ fieldErrors["owner.password"] }}
                  </p>
                </div>

                <div class="space-y-1.5">
                  <label for="storeName" class="text-xs font-medium text-foreground"
                    >Nama Toko *</label
                  >
                  <Input
                    id="storeName"
                    v-model="form.storeName"
                    placeholder="Kopi Nusantara"
                    required
                  />
                  <p v-if="fieldErrors['store.name']" class="text-xs text-destructive">
                    {{ fieldErrors["store.name"] }}
                  </p>
                </div>

                <div class="space-y-1.5">
                  <label for="whatsapp" class="text-xs font-medium text-foreground"
                    >No. WhatsApp</label
                  >
                  <Input
                    id="whatsapp"
                    v-model="form.whatsapp"
                    type="tel"
                    placeholder="0812xxxxxxxx"
                  />
                </div>

                <div class="space-y-1.5">
                  <label for="city" class="text-xs font-medium text-foreground">Kota</label>
                  <Input id="city" v-model="form.city" placeholder="Jakarta Selatan" />
                </div>

                <div class="space-y-1.5">
                  <label for="province" class="text-xs font-medium text-foreground">Provinsi</label>
                  <Input id="province" v-model="form.province" placeholder="DKI Jakarta" />
                </div>
              </div>

              <Button type="submit" size="lg" class="w-full" :disabled="submitting">
                {{ submitting ? "Membuat toko..." : "Aktifkan Uji Coba 30 Hari" }}
              </Button>

              <p class="text-center text-xs text-muted-foreground">
                Sudah punya akun?
                <RouterLink to="/login" class="font-medium text-primary hover:underline">
                  Masuk ke Owner Console
                </RouterLink>
              </p>
            </form>
          </div>
        </div>
      </div>
    </section>
  </MarketingLayout>
</template>
