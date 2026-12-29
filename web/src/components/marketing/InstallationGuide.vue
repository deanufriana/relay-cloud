<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import { TabsContent, TabsList, TabsRoot, TabsTrigger } from "reka-ui";
import { Check, Copy, Info, Laptop, Monitor, Terminal } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";

const activeTab = ref<"macos" | "windows">("macos");
const copied = ref(false);
const macCommand = "xattr -cr /Applications/Tunaique.app";
let copyResetTimer: ReturnType<typeof setTimeout> | undefined;

onMounted(() => {
  if (typeof navigator !== "undefined" && /win/i.test(navigator.userAgent)) {
    activeTab.value = "windows";
  }
});

onBeforeUnmount(() => {
  if (copyResetTimer) {
    clearTimeout(copyResetTimer);
  }
});

async function copyCommand() {
  try {
    await navigator.clipboard.writeText(macCommand);
  } catch {
    const textarea = document.createElement("textarea");
    textarea.value = macCommand;
    textarea.setAttribute("readonly", "");
    textarea.style.position = "fixed";
    textarea.style.opacity = "0";
    document.body.appendChild(textarea);
    textarea.select();
    document.execCommand("copy");
    document.body.removeChild(textarea);
  }

  copied.value = true;
  if (copyResetTimer) {
    clearTimeout(copyResetTimer);
  }
  copyResetTimer = setTimeout(() => {
    copied.value = false;
  }, 2000);
}
</script>

<template>
  <section id="panduan-instalasi" class="mt-14 pt-12 border-t border-border scroll-mt-20">
    <div class="mx-auto max-w-2xl">
      <div class="text-center space-y-2">
        <h2 class="text-2xl md:text-3xl font-semibold tracking-tight text-foreground">
          Panduan Instalasi
        </h2>
        <p class="text-sm md:text-base text-muted-foreground">
          Ikuti langkah singkat berikut sesuai sistem operasi perangkat Anda agar Tunaique berjalan
          lancar sejak pertama kali dibuka.
        </p>
      </div>

      <Alert variant="info" class="mt-6 rounded-xl px-4 py-3.5">
        <template #icon>
          <Info class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
        </template>
        <p class="text-sm leading-relaxed text-foreground">
          <strong class="font-semibold">Tenang, aplikasi ini aman digunakan.</strong>
          Peringatan keamanan hanya muncul pada pembukaan pertama karena installer saat ini belum
          menggunakan sertifikat <em>code-signing</em> Apple atau Microsoft—bukan karena aplikasi
          rusak atau berbahaya.
        </p>
      </Alert>

      <TabsRoot v-model="activeTab" class="mt-6">
        <TabsList
          aria-label="Pilih sistem operasi"
          class="grid grid-cols-2 rounded-sm border border-border bg-muted/40 p-0.5 text-sm font-medium"
        >
          <TabsTrigger
            value="macos"
            class="inline-flex items-center justify-center gap-2 rounded-sm py-2 px-3 text-muted-foreground transition-colors hover:text-foreground data-[state=active]:bg-background data-[state=active]:text-foreground data-[state=active]:shadow-2xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <Laptop class="size-4 shrink-0" aria-hidden="true" />
            <span>macOS</span>
          </TabsTrigger>
          <TabsTrigger
            value="windows"
            class="inline-flex items-center justify-center gap-2 rounded-sm py-2 px-3 text-muted-foreground transition-colors hover:text-foreground data-[state=active]:bg-background data-[state=active]:text-foreground data-[state=active]:shadow-2xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <Monitor class="size-4 shrink-0" aria-hidden="true" />
            <span>Windows</span>
          </TabsTrigger>
        </TabsList>

        <!-- macOS Instructions -->
        <TabsContent
          value="macos"
          class="mt-4 rounded-xl border border-border bg-card p-5 md:p-6 shadow-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <ol class="space-y-5">
            <li class="flex items-start gap-3.5">
              <span
                class="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary-soft font-mono text-xs font-semibold text-primary mt-0.5"
                aria-hidden="true"
                >1</span
              >
              <div class="min-w-0 space-y-1 text-sm leading-relaxed">
                <p class="font-semibold text-foreground">Unduh dan pasang aplikasi</p>
                <p class="text-muted-foreground">
                  Unduh file
                  <code
                    class="rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs text-foreground"
                    >.dmg</code
                  >
                  dari rilis terbaru, buka file tersebut, lalu seret
                  <code
                    class="rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs text-foreground"
                    >Tunaique.app</code
                  >
                  ke dalam folder
                  <code
                    class="rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs text-foreground"
                    >Applications</code
                  >.
                </p>
              </div>
            </li>

            <li class="flex items-start gap-3.5">
              <span
                class="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary-soft font-mono text-xs font-semibold text-primary mt-0.5"
                aria-hidden="true"
                >2</span
              >
              <div class="min-w-0 space-y-1 text-sm leading-relaxed">
                <p class="font-semibold text-foreground">
                  Jika muncul peringatan "Tunaique is damaged and can't be opened"
                </p>
                <p class="text-muted-foreground">
                  Pesan ini disebabkan oleh atribut karantina <em>Gatekeeper</em> pada macOS untuk
                  aplikasi unduhan yang belum ditandatangani (<em>unsigned</em>). Aplikasinya tidak
                  rusak dan dapat langsung dijalankan setelah langkah berikutnya.
                </p>
              </div>
            </li>

            <li class="flex items-start gap-3.5">
              <span
                class="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary-soft font-mono text-xs font-semibold text-primary mt-0.5"
                aria-hidden="true"
                >3</span
              >
              <div class="min-w-0 flex-1 space-y-3 text-sm leading-relaxed">
                <div class="space-y-1">
                  <p class="font-semibold text-foreground">
                    Jalankan perintah satu kali melalui Terminal
                  </p>
                  <p class="text-muted-foreground">
                    Salin perintah di bawah ini untuk menghapus tanda karantina dari macOS:
                  </p>
                </div>

                <div
                  class="flex items-center justify-between gap-2 rounded-sm border border-border bg-muted/40 p-2 pl-3"
                >
                  <div class="flex min-w-0 items-center gap-2 overflow-x-auto">
                    <Terminal class="size-4 shrink-0 text-muted-foreground" aria-hidden="true" />
                    <code class="font-mono text-xs sm:text-sm text-foreground whitespace-nowrap">{{
                      macCommand
                    }}</code>
                  </div>
                  <Button
                    variant="outline"
                    size="sm"
                    class="shrink-0 bg-background"
                    :aria-label="
                      copied
                        ? 'Perintah Terminal telah disalin'
                        : 'Salin perintah Terminal ke clipboard'
                    "
                    @click="copyCommand"
                  >
                    <Check
                      v-if="copied"
                      class="size-3.5 text-emerald-700 dark:text-emerald-400"
                      aria-hidden="true"
                    />
                    <Copy v-else class="size-3.5" aria-hidden="true" />
                    <span>{{ copied ? "Tersalin!" : "Salin" }}</span>
                  </Button>
                </div>
                <span class="sr-only" aria-live="polite">
                  {{ copied ? "Perintah Terminal berhasil disalin ke clipboard." : "" }}
                </span>

                <p
                  class="rounded-sm bg-surface-subtle px-3 py-2 text-xs leading-relaxed text-muted-foreground"
                >
                  <strong class="font-medium text-foreground">Tips membuka Terminal:</strong>
                  Tekan
                  <kbd
                    class="inline-flex items-center justify-center rounded-xs border border-border bg-background px-1.5 py-0.5 font-mono text-[11px] leading-none text-foreground align-middle"
                    >Cmd + Space</kbd
                  >, ketik <code class="font-mono text-foreground">Terminal</code>, lalu tekan
                  <kbd
                    class="inline-flex items-center justify-center rounded-xs border border-border bg-background px-1.5 py-0.5 font-mono text-[11px] leading-none text-foreground align-middle"
                    >Enter</kbd
                  >. Tempel (<em>paste</em>) perintah di atas, tekan
                  <kbd
                    class="inline-flex items-center justify-center rounded-xs border border-border bg-background px-1.5 py-0.5 font-mono text-[11px] leading-none text-foreground align-middle"
                    >Enter</kbd
                  >, lalu buka Tunaique dari folder <strong>Applications</strong> seperti biasa.
                </p>
              </div>
            </li>
          </ol>

          <p class="mt-5 pt-4 border-t border-border text-xs text-muted-foreground">
            Langkah ini hanya perlu dilakukan <strong>satu kali</strong> saat instalasi awal.
            Pembaruan otomatis di dalam aplikasi berikutnya tidak akan memerlukannya lagi.
          </p>
        </TabsContent>

        <!-- Windows Instructions -->
        <TabsContent
          value="windows"
          class="mt-4 rounded-xl border border-border bg-card p-5 md:p-6 shadow-xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
          <ol class="space-y-5">
            <li class="flex items-start gap-3.5">
              <span
                class="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary-soft font-mono text-xs font-semibold text-primary mt-0.5"
                aria-hidden="true"
                >1</span
              >
              <div class="min-w-0 space-y-1 text-sm leading-relaxed">
                <p class="font-semibold text-foreground">Unduh dan jalankan installer</p>
                <p class="text-muted-foreground">
                  Unduh installer Windows (<code
                    class="rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs text-foreground"
                    >.exe</code
                  >
                  atau
                  <code
                    class="rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs text-foreground"
                    >.msi</code
                  >), lalu klik dua kali untuk mulai memasang.
                </p>
              </div>
            </li>

            <li class="flex items-start gap-3.5">
              <span
                class="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary-soft font-mono text-xs font-semibold text-primary mt-0.5"
                aria-hidden="true"
                >2</span
              >
              <div class="min-w-0 space-y-1 text-sm leading-relaxed">
                <p class="font-semibold text-foreground">
                  Jika browser memperingatkan file jarang diunduh
                </p>
                <p class="text-muted-foreground">
                  Pilih opsi <strong class="font-medium text-foreground">Keep</strong> (atau
                  <em>Simpan</em>) agar browser tetap menyelesaikan unduhan installer Tunaique.
                </p>
              </div>
            </li>

            <li class="flex items-start gap-3.5">
              <span
                class="flex size-6 shrink-0 items-center justify-center rounded-full bg-primary-soft font-mono text-xs font-semibold text-primary mt-0.5"
                aria-hidden="true"
                >3</span
              >
              <div class="min-w-0 space-y-1 text-sm leading-relaxed">
                <p class="font-semibold text-foreground">Jika muncul "Windows protected your PC"</p>
                <p class="text-muted-foreground">
                  Pada jendela Windows Defender SmartScreen, klik
                  <strong class="font-medium text-foreground">More info</strong>, lalu klik tombol
                  <strong class="font-medium text-foreground">Run anyway</strong> untuk melanjutkan
                  instalasi.
                </p>
              </div>
            </li>
          </ol>

          <p class="mt-5 pt-4 border-t border-border text-xs text-muted-foreground">
            Langkah ini hanya perlu dilakukan <strong>satu kali</strong> saat instalasi awal.
            Setelah terpasang, Tunaique dapat dibuka langsung seperti aplikasi biasa.
          </p>
        </TabsContent>
      </TabsRoot>
    </div>
  </section>
</template>
