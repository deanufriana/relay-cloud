import { afterEach, describe, expect, it, vi } from "vite-plus/test";
import { compressImageFile, fitImageDimensions } from "../compressImage";

describe("fitImageDimensions", () => {
  it("keeps images already within maxDim unchanged", () => {
    expect(fitImageDimensions(200, 150, 512)).toEqual({ width: 200, height: 150 });
    expect(fitImageDimensions(512, 512, 512)).toEqual({ width: 512, height: 512 });
  });

  it("scales landscape images proportionally", () => {
    expect(fitImageDimensions(1024, 512, 512)).toEqual({ width: 512, height: 256 });
  });

  it("scales portrait images proportionally", () => {
    expect(fitImageDimensions(512, 1024, 512)).toEqual({ width: 256, height: 512 });
  });

  it("clamps minimum side to 1px for extreme aspect ratios", () => {
    expect(fitImageDimensions(5000, 1, 512)).toEqual({ width: 512, height: 1 });
  });
});

describe("compressImageFile", () => {
  afterEach(() => {
    vi.unstubAllGlobals();
  });

  function stubBrowser(options: {
    webpSupported: boolean;
    outputBytes: number;
    width?: number;
    height?: number;
  }) {
    const close = vi.fn();
    const fillRect = vi.fn();
    const ctx = {
      imageSmoothingEnabled: false,
      imageSmoothingQuality: "low",
      globalCompositeOperation: "source-over",
      fillStyle: "",
      drawImage: vi.fn(),
      fillRect,
    };
    const canvas = {
      width: 0,
      height: 0,
      getContext: () => ctx,
      toBlob: (cb: (b: Blob | null) => void, type: string) => {
        if (type === "image/webp" && !options.webpSupported) {
          cb(new Blob([new Uint8Array(options.outputBytes)], { type: "image/png" }));
          return;
        }
        cb(new Blob([new Uint8Array(options.outputBytes)], { type }));
      },
    };

    vi.stubGlobal(
      "createImageBitmap",
      vi.fn().mockResolvedValue({
        width: options.width ?? 1600,
        height: options.height ?? 1200,
        close,
      }),
    );
    vi.stubGlobal("document", {
      createElement: () => canvas,
    });

    return { close, ctx, fillRect, canvas };
  }

  it("falls back to JPEG with a white background when WebP encoding is unsupported and closes bitmap", async () => {
    const { close, ctx, fillRect, canvas } = stubBrowser({
      webpSupported: false,
      outputBytes: 100,
    });
    const input = new File([new Uint8Array(2000)], "photo.png", { type: "image/png" });

    const out = await compressImageFile(input);

    expect(out.name).toBe("photo.jpg");
    expect(out.type).toBe("image/jpeg");
    expect(canvas.width).toBe(800);
    expect(canvas.height).toBe(600);
    expect(ctx.globalCompositeOperation).toBe("destination-over");
    expect(ctx.fillStyle).toBe("#ffffff");
    expect(fillRect).toHaveBeenCalledWith(0, 0, 800, 600);
    expect(close).toHaveBeenCalledTimes(1);
  });

  it("keeps the original file when compressed output is not smaller and still closes bitmap", async () => {
    const { close } = stubBrowser({
      webpSupported: true,
      outputBytes: 2500,
    });
    const input = new File([new Uint8Array(2000)], "small.png", { type: "image/png" });

    const out = await compressImageFile(input);

    expect(out).toBe(input);
    expect(close).toHaveBeenCalledTimes(1);
  });
});
