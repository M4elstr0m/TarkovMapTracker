import { Undo2 } from "lucide-react";
import { modalStyles } from "@components/common/modalStyles";

function UndoButton({ onClick, disabled }) {
  return (
    <button
      className={modalStyles.buttonInline}
      onClick={onClick}
      disabled={disabled}
    >
      <Undo2 size={12} />
    </button>
  );
}

export default UndoButton;
