"use client";

import { useCallback } from "react";
import { useAtom } from "jotai";
import { aiAssistantOpenByWorkflowAtom } from "../store/atoms";

// Open state of the copilot drawer, scoped to the workflow being edited. The state lives in one
// atom keyed by workflow id, so opening the drawer in a workflow does not spill into the next one
// and returning to a workflow restores whatever it had.
export function useAssistantOpen(workflowId?: string) {
  const [openByWorkflow, setOpenByWorkflow] = useAtom(aiAssistantOpenByWorkflowAtom);
  const isOpen = Boolean(workflowId && openByWorkflow[workflowId]);

  const setOpen = useCallback(
    (value: boolean) => {
      if (!workflowId) return;
      setOpenByWorkflow((prev) => ({ ...prev, [workflowId]: value }));
    },
    [workflowId, setOpenByWorkflow],
  );

  const toggle = useCallback(() => {
    setOpen(!isOpen);
  }, [isOpen, setOpen]);

  return { isOpen, setOpen, toggle };
}
