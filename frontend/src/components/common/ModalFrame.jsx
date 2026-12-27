import { cn } from "@/utils/cn";
import BackgroundEffects from "@components/common/BackgroundEffects";
import CornerAccents from "@components/common/CornerAccents";

function ModalFrame({ isVisible, widthClass = "max-w-md", className = "", children }) {
  return (
    <div className={cn(S.wrapper, isVisible ? "opacity-100" : "opacity-0")}>
      {/* Background Visuals - Exact Base Copy */}
      <BackgroundEffects />

      <div
        className={cn(
          S.container,
          widthClass,
          className,
          isVisible ? S.containerOpen : S.containerHidden,
        )}
      >
        {/* Decorative Corners - Exact Base Copy */}
        <CornerAccents />
        {children}
      </div>
    </div>
  );
}

export default ModalFrame;

const S = {
  wrapper:
    "fixed inset-0 z-[2000] flex items-center justify-center bg-black/60 font-mono text-emerald-500 overflow-hidden transition-opacity duration-700 ease-in-out",
  container:
    "relative w-full p-8 bg-black/80 backdrop-blur-md border border-emerald-900/40 shadow-2xl flex flex-col gap-6 transition-all duration-500 ease-in-out",
  containerOpen: "scale-100 opacity-100 blur-none",
  containerHidden: "scale-x-0 scale-y-[0.05] opacity-0 blur-sm",
};
