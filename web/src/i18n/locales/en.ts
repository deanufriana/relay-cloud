import { commonEn } from "./common";
import { authEn } from "./auth";
import { marketingEn } from "./marketing";
import { ownerEn } from "./owner";
import { opsEn } from "./ops";
import { publicMenuEn } from "./publicMenu";
import type { MessageSchema } from "./id";

const en: MessageSchema = {
  common: commonEn,
  auth: authEn,
  marketing: marketingEn,
  owner: ownerEn,
  ops: opsEn,
  publicMenu: publicMenuEn,
};

export default en;
