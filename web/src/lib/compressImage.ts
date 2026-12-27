const MAX_DIM = 800;
const QUALITY = 0.85;

export function fitImageDimensions(
  width: number,
  height: number,
  maxDim = MAX_DIM,
): { width: number; height: number } {
  if (width <= 0 || height <= 0 || (width <= maxDim && height <= maxDim)) {
    return { width, height };
  }
  if (width >= height) {
    return { width: maxDim, height: Math.max(1, Math.round((height * maxDim) / width)) };
  }
  return { width: Math.max(1, Math.round((width * maxDim) / height)), height: maxDim };
}

function canvasToBlob(
  canvas: HTMLCanvasElement,
  type: string,
  quality: number,
): Promise<Blob | null> {
  return new Promise((resolve) => canvas.toBlob(resolve, type, quality));
}

function replaceExtension(filename: string, ext: string): string {
  const dot = filename.lastIndexOf(".");
  const base = dot > 0 ? filename.slice(0, dot) : filename || "image";
  return `${base}${ext}`;
}

/**
 * Downscales and re-encodes an image to WebP (with JPEG fallback) before upload.
 * Falls back to the original file if decoding/encoding is unsupported or larger.
 */
export async function compressImageFile(file: File): Promise<File> {
  if (typeof createImageBitmap !== "function" || typeof document === "undefined") {
    return file;
  }

  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(file);
  } catch {
    return file;
  }

  try {
    const { width, height } = fitImageDimensions(bitmap.width, bitmap.height, MAX_DIM);
    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext("2d");
    if (!ctx) return file;

    ctx.imageSmoothingEnabled = true;
    ctx.imageSmoothingQuality = "high";
    ctx.drawImage(bitmap, 0, 0, width, height);

    let blob = await canvasToBlob(canvas, "image/webp", QUALITY);
    let ext = ".webp";
    if (!blob || blob.type !== "image/webp") {
      // Paint white behind the image so transparent pixels do not turn black in JPEG.
      ctx.globalCompositeOperation = "destination-over";
      ctx.fillStyle = "#ffffff";
      ctx.fillRect(0, 0, width, height);
      blob = await canvasToBlob(canvas, "image/jpeg", QUALITY);
      ext = ".jpg";
    }
    if (!blob || blob.size >= file.size) {
      return file;
    }

    return new File([blob], replaceExtension(file.name, ext), { type: blob.type });
  } finally {
    bitmap.close();
  }
}
