export interface GoogleCredentialResponse {
  credential?: string;
}

interface GoogleIdentityAccounts {
  id: {
    initialize: (config: {
      client_id: string;
      callback: (response: GoogleCredentialResponse) => void;
    }) => void;
    renderButton: (
      parent: HTMLElement,
      options: {
        theme?: "outline" | "filled_blue" | "filled_black";
        size?: "large" | "medium" | "small";
        text?: "signin_with" | "signup_with" | "continue_with" | "signin";
        shape?: "rectangular" | "pill" | "circle" | "square";
        width?: number;
        locale?: string;
      },
    ) => void;
  };
}

declare global {
  interface Window {
    google?: {
      accounts?: GoogleIdentityAccounts;
    };
  }
}

const GIS_SCRIPT_SRC = "https://accounts.google.com/gsi/client";
let loadPromise: Promise<GoogleIdentityAccounts> | null = null;

export function loadGoogleIdentity(): Promise<GoogleIdentityAccounts> {
  if (typeof window === "undefined") {
    return Promise.reject(new Error("Google Sign-In is only available in the browser"));
  }
  if (window.google?.accounts?.id) {
    return Promise.resolve(window.google.accounts);
  }
  if (loadPromise) return loadPromise;

  loadPromise = new Promise((resolve, reject) => {
    const existing = document.querySelector<HTMLScriptElement>(`script[src="${GIS_SCRIPT_SRC}"]`);
    if (existing) {
      existing.addEventListener("load", () => {
        if (window.google?.accounts?.id) resolve(window.google.accounts);
        else reject(new Error("Google Identity Services failed to initialize"));
      });
      existing.addEventListener("error", () => {
        loadPromise = null;
        reject(new Error("Failed to load Google Identity Services"));
      });
      return;
    }

    const script = document.createElement("script");
    script.src = GIS_SCRIPT_SRC;
    script.async = true;
    script.defer = true;
    script.onload = () => {
      if (window.google?.accounts?.id) resolve(window.google.accounts);
      else reject(new Error("Google Identity Services failed to initialize"));
    };
    script.onerror = () => {
      loadPromise = null;
      reject(new Error("Failed to load Google Identity Services"));
    };
    document.head.appendChild(script);
  });

  return loadPromise;
}
