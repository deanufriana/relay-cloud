<script setup lang="ts">
import { BrowserMultiFormatReader, type IScannerControls } from "@zxing/browser";
import { Loader2, RefreshCw, TriangleAlert } from "@lucide/vue";
import { onBeforeUnmount, ref, useTemplateRef, watch } from "vue";
import { useI18n } from "vue-i18n";
import Button from "@/components/ui/Button.vue";
import Dialog from "@/components/ui/Dialog.vue";

const STORAGE_KEY = "tunaique.camera.deviceId";

const props = defineProps<{
  open: boolean;
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
  decode: [code: string];
}>();

const { t } = useI18n();
const videoRef = useTemplateRef<HTMLVideoElement>("videoRef");

const cameras = ref<MediaDeviceInfo[]>([]);
const selectedDeviceId = ref("");
const starting = ref(false);
const errorMessage = ref("");

let reader: BrowserMultiFormatReader | null = null;
let controls: IScannerControls | null = null;
let startSeq = 0;

function stopStream() {
  startSeq += 1;
  try {
    controls?.stop();
  } catch {
    // Ignore stop errors when camera was already released.
  }
  controls = null;
  const video = videoRef.value;
  if (video && video.srcObject instanceof MediaStream) {
    for (const track of video.srcObject.getTracks()) {
      track.stop();
    }
    video.srcObject = null;
  }
}

async function startCamera(deviceId?: string) {
  stopStream();
  const seq = startSeq;
  errorMessage.value = "";
  starting.value = true;

  if (typeof navigator === "undefined" || !navigator.mediaDevices?.getUserMedia) {
    errorMessage.value = t("owner.products.scanner.unsupported");
    starting.value = false;
    return;
  }

  try {
    if (!reader) {
      reader = new BrowserMultiFormatReader();
    }

    const available = await BrowserMultiFormatReader.listVideoInputDevices();
    if (seq !== startSeq || !props.open) return;
    cameras.value = available;

    const preferredId =
      deviceId ||
      selectedDeviceId.value ||
      (typeof localStorage !== "undefined" ? localStorage.getItem(STORAGE_KEY) || "" : "");

    const matched = available.find((d) => d.deviceId === preferredId);
    const activeId = matched?.deviceId || available[0]?.deviceId || undefined;
    if (activeId) {
      selectedDeviceId.value = activeId;
      if (typeof localStorage !== "undefined") {
        localStorage.setItem(STORAGE_KEY, activeId);
      }
    }

    const videoEl = videoRef.value;
    if (!videoEl) {
      starting.value = false;
      return;
    }

    const activeControls = await reader.decodeFromVideoDevice(activeId, videoEl, (result) => {
      if (!result) return;
      const code = result.getText().trim();
      if (!code) return;
      emit("decode", code);
      stopStream();
      emit("update:open", false);
    });
    if (seq !== startSeq || !props.open) {
      try {
        activeControls.stop();
      } catch {
        // Ignore stop error if stream already ended.
      }
      if (videoEl.srcObject instanceof MediaStream) {
        for (const track of videoEl.srcObject.getTracks()) track.stop();
        videoEl.srcObject = null;
      }
      return;
    }
    controls = activeControls;
  } catch (err) {
    const name = err instanceof Error ? err.name : "";
    if (name === "NotAllowedError" || name === "PermissionDeniedError") {
      errorMessage.value = t("owner.products.scanner.permissionDenied");
    } else if (name === "NotFoundError" || name === "DevicesNotFoundError") {
      errorMessage.value = t("owner.products.scanner.noCamera");
    } else {
      errorMessage.value = t("owner.products.scanner.startError");
    }
  } finally {
    starting.value = false;
  }
}

function switchCamera() {
  if (cameras.value.length <= 1) return;
  const idx = cameras.value.findIndex((c) => c.deviceId === selectedDeviceId.value);
  const next = cameras.value[(idx + 1) % cameras.value.length];
  if (next) {
    void startCamera(next.deviceId);
  }
}

watch(
  () => props.open,
  (open) => {
    if (open) {
      setTimeout(() => {
        if (props.open) void startCamera();
      }, 80);
    } else {
      stopStream();
    }
  },
);

onBeforeUnmount(() => {
  stopStream();
});
</script>

<template>
  <Dialog
    :open="props.open"
    :title="t('owner.products.scanner.title')"
    :description="t('owner.products.scanner.description')"
    @update:open="emit('update:open', $event)"
  >
    <div class="space-y-3">
      <div
        class="relative aspect-video w-full overflow-hidden rounded-lg border border-border bg-black"
      >
        <video ref="videoRef" class="h-full w-full object-cover" autoplay muted playsinline />

        <div
          v-if="starting"
          class="absolute inset-0 flex flex-col items-center justify-center gap-2 bg-black/70 text-xs text-white"
        >
          <Loader2 class="h-5 w-5 animate-spin" />
          <span>{{ t("owner.products.scanner.starting") }}</span>
        </div>

        <div
          v-else-if="errorMessage"
          class="absolute inset-0 flex flex-col items-center justify-center gap-2 bg-black/85 p-4 text-center text-xs text-white"
        >
          <TriangleAlert class="h-6 w-6 text-amber-400" />
          <p class="max-w-xs">{{ errorMessage }}</p>
          <Button size="sm" variant="secondary" @click="startCamera()">
            {{ t("owner.products.scanner.retry") }}
          </Button>
        </div>

        <div
          v-if="!starting && !errorMessage"
          aria-hidden="true"
          class="pointer-events-none absolute inset-0 flex items-center justify-center"
        >
          <div
            class="h-36 w-36 rounded-lg border-2 border-white/80 shadow-[0_0_0_999px_rgba(0,0,0,0.28)]"
          />
        </div>
      </div>

      <div class="flex items-center justify-between gap-2 pt-1">
        <Button
          v-if="cameras.length > 1"
          type="button"
          variant="outline"
          size="sm"
          @click="switchCamera"
        >
          <RefreshCw class="h-3.5 w-3.5" />
          {{ t("owner.products.scanner.switchCamera") }}
        </Button>
        <span v-else />
        <Button type="button" variant="outline" @click="emit('update:open', false)">
          {{ t("owner.products.form.cancel") }}
        </Button>
      </div>
    </div>
  </Dialog>
</template>
