<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from "vue";
import { useI18n } from "vue-i18n";
import { TabsContent, TabsList, TabsRoot, TabsTrigger } from "reka-ui";
import { Check, Copy, Info, Laptop, Monitor, Smartphone, Terminal } from "@lucide/vue";
import Alert from "@/components/ui/Alert.vue";
import Button from "@/components/ui/Button.vue";

const { t } = useI18n();

const activeTab = ref<"macos" | "windows" | "android">("macos");
const copied = ref(false);
const macCommand = "xattr -cr /Applications/Tunaique.app";
let copyResetTimer: ReturnType<typeof setTimeout> | undefined;

onMounted(() => {
  if (typeof navigator !== "undefined") {
    if (/android/i.test(navigator.userAgent)) {
      activeTab.value = "android";
    } else if (/win/i.test(navigator.userAgent)) {
      activeTab.value = "windows";
    }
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
          {{ t("marketing.installation.title") }}
        </h2>
        <p class="text-sm md:text-base text-muted-foreground">
          {{ t("marketing.installation.subtitle") }}
        </p>
      </div>

      <Alert variant="info" class="mt-6 rounded-xl px-4 py-3.5">
        <template #icon>
          <Info class="mt-0.5 size-4 shrink-0 text-primary" aria-hidden="true" />
        </template>
        <p class="text-sm leading-relaxed text-foreground">
          <strong class="font-semibold">{{ t("marketing.installation.alertStrong") }}</strong>
          {{ t("marketing.installation.alertBefore") }}
          <em>{{ t("marketing.installation.alertEm") }}</em>
          {{ t("marketing.installation.alertAfter") }}
        </p>
      </Alert>

      <TabsRoot v-model="activeTab" class="mt-6">
        <TabsList
          :aria-label="t('marketing.installation.osAria')"
          class="grid grid-cols-3 rounded-sm border border-border bg-muted/40 p-0.5 text-sm font-medium"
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
          <TabsTrigger
            value="android"
            class="inline-flex items-center justify-center gap-2 rounded-sm py-2 px-3 text-muted-foreground transition-colors hover:text-foreground data-[state=active]:bg-background data-[state=active]:text-foreground data-[state=active]:shadow-2xs focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          >
            <Smartphone class="size-4 shrink-0" aria-hidden="true" />
            <span>Android</span>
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
                <p class="font-semibold text-foreground">
                  {{ t("marketing.installation.macos.step1Title") }}
                </p>
                <p class="text-muted-foreground">
                  {{ t("marketing.installation.macos.step1Part1") }}
                  <code
                    class="rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs text-foreground"
                    >.dmg</code
                  >
                  {{ t("marketing.installation.macos.step1Part2") }}
                  <code
                    class="rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs text-foreground"
                    >Tunaique.app</code
                  >
                  {{ t("marketing.installation.macos.step1Part3") }}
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
                  {{ t("marketing.installation.macos.step2Title") }}
                </p>
                <p class="text-muted-foreground">
                  {{ t("marketing.installation.macos.step2Part1") }}
                  <em>{{ t("marketing.installation.macos.step2Em1") }}</em>
                  {{ t("marketing.installation.macos.step2Part2")
                  }}<em>{{ t("marketing.installation.macos.step2Em2") }}</em
                  >{{ t("marketing.installation.macos.step2Part3") }}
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
                    {{ t("marketing.installation.macos.step3Title") }}
                  </p>
                  <p class="text-muted-foreground">
                    {{ t("marketing.installation.macos.step3Desc") }}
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
                        ? t('marketing.installation.macos.copiedAria')
                        : t('marketing.installation.macos.copyAria')
                    "
                    @click="copyCommand"
                  >
                    <Check
                      v-if="copied"
                      class="size-3.5 text-emerald-700 dark:text-emerald-400"
                      aria-hidden="true"
                    />
                    <Copy v-else class="size-3.5" aria-hidden="true" />
                    <span>{{
                      copied
                        ? t("marketing.installation.macos.copied")
                        : t("marketing.installation.macos.copy")
                    }}</span>
                  </Button>
                </div>
                <span class="sr-only" aria-live="polite">
                  {{ copied ? t("marketing.installation.macos.copiedLive") : "" }}
                </span>

                <p
                  class="rounded-sm bg-surface-subtle px-3 py-2 text-xs leading-relaxed text-muted-foreground"
                >
                  <strong class="font-medium text-foreground">{{
                    t("marketing.installation.macos.tipStrong")
                  }}</strong>
                  {{ t("marketing.installation.macos.tipPart1") }}
                  <kbd
                    class="inline-flex items-center justify-center rounded-xs border border-border bg-background px-1.5 py-0.5 font-mono text-[11px] leading-none text-foreground align-middle"
                    >Cmd + Space</kbd
                  >{{ t("marketing.installation.macos.tipPart2") }}
                  <code class="font-mono text-foreground">Terminal</code
                  >{{ t("marketing.installation.macos.tipPart3") }}
                  <kbd
                    class="inline-flex items-center justify-center rounded-xs border border-border bg-background px-1.5 py-0.5 font-mono text-[11px] leading-none text-foreground align-middle"
                    >Enter</kbd
                  >{{ t("marketing.installation.macos.tipPart4")
                  }}<em>{{ t("marketing.installation.macos.tipEm") }}</em
                  >{{ t("marketing.installation.macos.tipPart5") }}
                  <kbd
                    class="inline-flex items-center justify-center rounded-xs border border-border bg-background px-1.5 py-0.5 font-mono text-[11px] leading-none text-foreground align-middle"
                    >Enter</kbd
                  >{{ t("marketing.installation.macos.tipPart6") }}
                  <strong>{{ t("marketing.installation.macos.tipFolder") }}</strong>
                  {{ t("marketing.installation.macos.tipPart7") }}
                </p>
              </div>
            </li>
          </ol>

          <p class="mt-5 pt-4 border-t border-border text-xs text-muted-foreground">
            {{ t("marketing.installation.macos.notePart1") }}
            <strong>{{ t("marketing.installation.macos.noteStrong") }}</strong>
            {{ t("marketing.installation.macos.notePart2") }}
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
                <p class="font-semibold text-foreground">
                  {{ t("marketing.installation.windows.step1Title") }}
                </p>
                <p class="text-muted-foreground">
                  {{ t("marketing.installation.windows.step1Part1")
                  }}<code
                    class="rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs text-foreground"
                    >.exe</code
                  >
                  {{ t("marketing.installation.windows.step1Or") }}
                  <code
                    class="rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs text-foreground"
                    >.msi</code
                  >{{ t("marketing.installation.windows.step1Part2") }}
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
                  {{ t("marketing.installation.windows.step2Title") }}
                </p>
                <p class="text-muted-foreground">
                  {{ t("marketing.installation.windows.step2Part1") }}
                  <strong class="font-medium text-foreground">{{
                    t("marketing.installation.windows.step2Strong")
                  }}</strong>
                  {{ t("marketing.installation.windows.step2Part2") }}
                  <em>{{ t("marketing.installation.windows.step2Em") }}</em
                  >{{ t("marketing.installation.windows.step2Part3") }}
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
                <p class="font-semibold text-foreground">
                  {{ t("marketing.installation.windows.step3Title") }}
                </p>
                <p class="text-muted-foreground">
                  {{ t("marketing.installation.windows.step3Part1") }}
                  <strong class="font-medium text-foreground">{{
                    t("marketing.installation.windows.step3Strong1")
                  }}</strong>{{ t("marketing.installation.windows.step3Part2") }}
                  <strong class="font-medium text-foreground">{{
                    t("marketing.installation.windows.step3Strong2")
                  }}</strong>
                  {{ t("marketing.installation.windows.step3Part3") }}
                </p>
              </div>
            </li>
          </ol>

          <p class="mt-5 pt-4 border-t border-border text-xs text-muted-foreground">
            {{ t("marketing.installation.windows.notePart1") }}
            <strong>{{ t("marketing.installation.windows.noteStrong") }}</strong>
            {{ t("marketing.installation.windows.notePart2") }}
          </p>
        </TabsContent>

        <!-- Android APK Instructions -->
        <TabsContent
          value="android"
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
                <p class="font-semibold text-foreground">
                  {{ t("marketing.installation.android.step1Title") }}
                </p>
                <p class="text-muted-foreground">
                  {{ t("marketing.installation.android.step1Part1") }}
                  <code
                    class="rounded-xs border border-border bg-muted/60 px-1.5 py-0.5 font-mono text-xs text-foreground"
                    >.apk</code
                  >
                  {{ t("marketing.installation.android.step1Part2") }}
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
                  {{ t("marketing.installation.android.step2Title") }}
                </p>
                <p class="text-muted-foreground">
                  {{ t("marketing.installation.android.step2Part1") }}
                  <strong class="font-medium text-foreground">{{
                    t("marketing.installation.android.step2Strong")
                  }}</strong>
                  {{ t("marketing.installation.android.step2Part2") }}
                  <em>{{ t("marketing.installation.android.step2Em") }}</em>
                  {{ t("marketing.installation.android.step2Part3") }}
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
                <p class="font-semibold text-foreground">
                  {{ t("marketing.installation.android.step3Title") }}
                </p>
                <p class="text-muted-foreground">
                  {{ t("marketing.installation.android.step3Part1") }}
                  <strong class="font-medium text-foreground">{{
                    t("marketing.installation.android.step3Strong")
                  }}</strong>{{ t("marketing.installation.android.step3Part2") }}
                </p>
              </div>
            </li>
          </ol>

          <p class="mt-5 pt-4 border-t border-border text-xs text-muted-foreground">
            {{ t("marketing.installation.android.notePart1") }}
            <strong>{{ t("marketing.installation.android.noteStrong") }}</strong>
            {{ t("marketing.installation.android.notePart2") }}
          </p>
        </TabsContent>
      </TabsRoot>
    </div>
  </section>
</template>
