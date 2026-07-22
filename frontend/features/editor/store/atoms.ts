import { atom } from "jotai";

export interface EditorInstance {
  getNodes: () => any[];
  getEdges: () => any[];
}

export const editorAtom = atom<EditorInstance | null>(null);
