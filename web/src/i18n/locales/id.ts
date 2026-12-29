import { commonId } from "./common";
import { authId } from "./auth";
import { marketingId } from "./marketing";
import { ownerId } from "./owner";
import { opsId } from "./ops";

const id = {
  common: commonId,
  auth: authId,
  marketing: marketingId,
  owner: ownerId,
  ops: opsId,
};

export type MessageSchema = typeof id;
export default id;
