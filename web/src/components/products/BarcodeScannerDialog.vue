<script setup lang="ts">
import { BrowserMultiFormatReader, HTMLCanvasElementLuminanceSource } from "@zxing/browser";
import {
  BarcodeFormat,
  BinaryBitmap,
  DecodeHintType,
  GlobalHistogramBinarizer,
  HybridBinarizer,
} from "@zxing/library";
import { Loader2, RefreshCw, TriangleAlert } from "@lucide/vue";
import { onBeforeUnmount, ref, useTemplateRef, watch } from "vue";
import { useI18n } from "vue-i18n";
import Button from "@/components/ui/Button.vue";
import Dialog from "@/components/ui/Dialog.vue";

const STORAGE_KEY = "tunaique.camera.deviceId";
const SCAN_INTERVAL_MS = 100;
const MAX_DECODE_WIDTH = 640;

const SUPPORTED_FORMATS: BarcodeFormat[] = [
  BarcodeFormat.QR_CODE,
  BarcodeFormat.EAN_13,
  BarcodeFormat.EAN_8,
  BarcodeFormat.UPC_A,
  BarcodeFormat.UPC_E,
  BarcodeFormat.CODE_128,
  BarcodeFormat.CODE_39,
  BarcodeFormat.CODE_93,
  BarcodeFormat.ITF,
  BarcodeFormat.DATA_MATRIX,
  BarcodeFormat.CODABAR,
];

const NATIVE_FORMATS = [
  "qr_code",
  "ean_13",
  "ean_8",
  "upc_a",
  "upc_e",
  "code_128",
  "code_39",
  "code_93",
  "itf",
  "data_matrix",
  "codabar",
] as const;

interface NativeDetectedBarcode {
  rawValue?: string;
}

interface NativeBarcodeDetector {
  detect(source: ImageBitmapSource): Promise<NativeDetectedBarcode[]>;
}

interface BarcodeDetectorCtor {
  new (options?: { formats?: readonly string[] }): NativeBarcodeDetector;
}

function createNativeDetector(): NativeBarcodeDetector | null {
  if (typeof window === "undefined") return null;
  const ctor = (window as unknown as { BarcodeDetector?: BarcodeDetectorCtor }).BarcodeDetector;
  if (!ctor) return null;
  try {
    return new ctor({ formats: NATIVE_FORMATS });
  } catch {
    try {
      return new ctor();
    } catch {
      return null;
    }
  }
}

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
let openTimer: ReturnType<typeof setTimeout> | null = null;
let scanTimer: ReturnType<typeof setTimeout> | null = null;
let activeStream: MediaStream | null = null;
let startSeq = 0;

function ensureReader(): BrowserMultiFormatReader {
  if (!reader) {
    const hints = new Map();
    hints.set(DecodeHintType.TRY_HARDER, true);
    hints.set(DecodeHintType.POSSIBLE_FORMATS, SUPPORTED_FORMATS);
    reader = new BrowserMultiFormatReader(hints);
  }
  return reader;
}

function stopStream() {
  startSeq += 1;
  if (openTimer) {
    clearTimeout(openTimer);
    openTimer = null;
  }
  if (scanTimer) {
    clearTimeout(scanTimer);
    scanTimer = null;
  }
  const stream = activeStream;
  if (stream) {
    for (const track of stream.getTracks()) {
      track.stop();
    }
    activeStream = null;
  }
  const video = videoRef.value;
  if (video && video.srcObject instanceof MediaStream) {
    if (video.srcObject !== stream) {
      for (const track of video.srcObject.getTracks()) {
        track.stop();
      }
    }
    video.srcObject = null;
  }
}

function waitForVideoDimensions(video: HTMLVideoElement, seq: number): Promise<boolean> {
  if (video.videoWidth > 0 && video.videoHeight > 0) {
    return Promise.resolve(true);
  }
  return new Promise((resolve) => {
    const timeout = setTimeout(() => {
      cleanup();
      resolve(video.videoWidth > 0 && video.videoHeight > 0);
    }, 3000);
    const onReady = () => {
      if (video.videoWidth > 0 && video.videoHeight > 0) {
        cleanup();
        resolve(true);
      }
    };
    const cleanup = () => {
      clearTimeout(timeout);
      video.removeEventListener("loadedmetadata", onReady);
      video.removeEventListener("loadeddata", onReady);
      video.removeEventListener("playing", onReady);
    };
    if (seq !== startSeq) {
      cleanup();
      resolve(false);
      return;
    }
    video.addEventListener("loadedmetadata", onReady);
    video.addEventListener("loadeddata", onReady);
    video.addEventListener("playing", onReady);
  });
}

function decodeCanvasWithZxing(
  codeReader: BrowserMultiFormatReader,
  canvas: HTMLCanvasElement,
  useGlobal: boolean,
  invert: boolean,
): string {
  const luminance = new HTMLCanvasElementLuminanceSource(canvas);
  const source = invert ? luminance.invert() : luminance;
  const binarizer = useGlobal ? new GlobalHistogramBinarizer(source) : new HybridBinarizer(source);
  const result = codeReader.decodeBitmap(new BinaryBitmap(binarizer));
  return result.getText().trim();
}

function startScanLoop(videoEl: HTMLVideoElement, seq: number) {
  const nativeDetector = createNativeDetector();
  const codeReader = ensureReader();
  const canvas = document.createElement("canvas");
  let ctx: CanvasRenderingContext2D | null = null;
  try {
    ctx = canvas.getContext("2d", { willReadFrequently: true });
  } catch {
    ctx = canvas.getContext("2d");
  }
  if (!ctx) return;

  let pass = 0;

  const tick = async () => {
    if (seq !== startSeq || !props.open) return;

    if (videoEl.videoWidth > 0 && videoEl.videoHeight > 0 && !videoEl.paused && !videoEl.ended) {
      let decodedText = "";

      if (nativeDetector) {
        try {
          const hits = await nativeDetector.detect(videoEl);
          decodedText = hits.find((h) => h.rawValue?.trim())?.rawValue?.trim() ?? "";
        } catch {
          // Fall through to ZXing on this frame.
        }
      }

      if (!decodedText) {
        const vw = videoEl.videoWidth;
        const vh = videoEl.videoHeight;
        const crop = pass % 2 === 1;
        const sx = crop ? Math.floor(vw * 0.175) : 0;
        const sy = crop ? Math.floor(vh * 0.175) : 0;
        const sw = crop ? Math.floor(vw * 0.65) : vw;
        const sh = crop ? Math.floor(vh * 0.65) : vh;

        const scale = sw > MAX_DECODE_WIDTH ? MAX_DECODE_WIDTH / sw : 1;
        const dw = Math.max(1, Math.round(sw * scale));
        const dh = Math.max(1, Math.round(sh * scale));

        if (canvas.width !== dw || canvas.height !== dh) {
          canvas.width = dw;
          canvas.height = dh;
        }
        ctx.drawImage(videoEl, sx, sy, sw, sh, 0, 0, dw, dh);

        const useGlobal = pass % 4 === 0 || pass % 4 === 1;
        const invert = pass % 6 === 5;
        pass = (pass + 1) % 12;

        try {
          decodedText = decodeCanvasWithZxing(codeReader, canvas, useGlobal, invert);
        } catch {
          // Ignore per-frame decode errors so the live camera feed stays active.
        }
      }

      if (seq !== startSeq || !props.open) return;
      if (decodedText) {
        emit("decode", decodedText);
        stopStream();
        emit("update:open", false);
        return;
      }
    }

    scanTimer = setTimeout(() => {
      void tick();
    }, SCAN_INTERVAL_MS);
  };

  void tick();
}

async function openMediaStream(preferredId?: string): Promise<MediaStream> {
  const baseVideo: MediaTrackConstraints = {
    width: { ideal: 1280 },
    height: { ideal: 720 },
  };
  if (preferredId) {
    try {
      return await navigator.mediaDevices.getUserMedia({
        video: { ...baseVideo, deviceId: { exact: preferredId } },
        audio: false,
      });
    } catch (err) {
      const name = err instanceof Error ? err.name : "";
      if (name === "NotAllowedError" || name === "PermissionDeniedError") {
        throw err;
      }
    }
  }
  return navigator.mediaDevices.getUserMedia({
    video: { ...baseVideo, facingMode: { ideal: "environment" } },
    audio: false,
  });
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
    const savedId =
      deviceId ||
      selectedDeviceId.value ||
      (typeof localStorage !== "undefined" ? localStorage.getItem(STORAGE_KEY) || "" : "");

    const stream = await openMediaStream(savedId || undefined);
    if (seq !== startSeq || !props.open) {
      for (const track of stream.getTracks()) track.stop();
      return;
    }
    activeStream = stream;

    const available = await BrowserMultiFormatReader.listVideoInputDevices();
    if (seq !== startSeq || !props.open) return;
    cameras.value = available;

    const trackDeviceId = stream.getVideoTracks()[0]?.getSettings().deviceId || "";
    const activeId = trackDeviceId || available[0]?.deviceId || "";
    if (activeId) {
      selectedDeviceId.value = activeId;
      if (typeof localStorage !== "undefined") {
        localStorage.setItem(STORAGE_KEY, activeId);
      }
    }

    const videoEl = videoRef.value;
    if (!videoEl) {
      stopStream();
      starting.value = false;
      return;
    }

    videoEl.srcObject = stream;
    await videoEl.play().catch(() => {});
    const ready = await waitForVideoDimensions(videoEl, seq);
    if (seq !== startSeq || !props.open) return;
    if (!ready) {
      errorMessage.value = t("owner.products.scanner.startError");
      return;
    }

    startScanLoop(videoEl, seq);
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
    if (seq === startSeq) {
      starting.value = false;
    }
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
      if (openTimer) clearTimeout(openTimer);
      openTimer = setTimeout(() => {
        openTimer = null;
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
        <video ref="videoRef" class="h-full w-full object-contain" autoplay muted playsinline />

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
            class="h-44 w-44 rounded-lg border-2 border-white/75 shadow-[0_0_0_999px_rgba(0,0,0,0.22)]"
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
