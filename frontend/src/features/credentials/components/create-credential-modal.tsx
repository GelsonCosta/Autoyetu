import { useState } from "react";
import { Button } from "@/components/ui/button";
import { Plus } from "lucide-react";
import { CredentialDrawer } from "./credential-drawer";

interface CreateCredentialModalProps {
  trigger?: React.ReactNode;
  open?: boolean;
  onOpenChange?: (open: boolean) => void;
  defaultMode?: "preset" | "manual";
}

export function CreateCredentialModal({
  trigger,
  open: controlledOpen,
  onOpenChange: controlledOnOpenChange,
  defaultMode = "manual",
}: CreateCredentialModalProps = {}) {
  const [uncontrolledOpen, setUncontrolledOpen] = useState(false);

  const isControlled = controlledOpen !== undefined;
  const isOpen = isControlled ? controlledOpen : uncontrolledOpen;
  const setIsOpen = isControlled ? (controlledOnOpenChange ?? (() => {})) : setUncontrolledOpen;

  return (
    <>
      {trigger ? (
        <div onClick={() => setIsOpen(true)} className="inline-block cursor-pointer">
          {trigger}
        </div>
      ) : (
        !isControlled && (
          <Button
            type="button"
            variant="outline"
            size="sm"
            onClick={() => setIsOpen(true)}
            className="h-7 px-2.5 text-xs gap-1.5 font-medium border-dashed hover:border-primary hover:text-primary transition-colors"
          >
            <Plus className="w-3.5 h-3.5 text-primary" />
            <span>Nova Credencial</span>
          </Button>
        )
      )}

      <CredentialDrawer
        open={isOpen}
        onOpenChange={setIsOpen}
        initialMode={defaultMode}
      />
    </>
  );
}
