import { useEffect, useRef, useState } from "react";
import { cn } from "@/utils/cn";

// same look as the map selector, a native select can't be themed this far
function Select({ value, options, onChange, className }) {
  const [isOpen, setIsOpen] = useState(false);
  const containerRef = useRef(null);

  useEffect(() => {
    if (!isOpen) return;

    const closeOnOutsidePress = (e) => {
      if (!containerRef.current.contains(e.target)) setIsOpen(false);
    };
    document.addEventListener("mousedown", closeOnOutsidePress);

    return () => document.removeEventListener("mousedown", closeOnOutsidePress);
  }, [isOpen]);

  const selected = options.find((option) => option.value === value);

  return (
    <div ref={containerRef} className={cn(S.container, className)}>
      <button
        type="button"
        onClick={() => setIsOpen(!isOpen)}
        className={S.selectField}
      >
        {selected?.label}
        <span className="absolute right-3 opacity-30 text-[10px]">▼</span>
      </button>

      {isOpen && (
        <div className={cn(S.dropdownList, "custom-scrollbar")}>
          {options.map((option) => (
            <div
              key={option.value}
              className={S.option}
              onClick={() => {
                onChange(option.value);
                setIsOpen(false);
              }}
            >
              {option.label}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}

export default Select;

const S = {
  container: "relative flex flex-1 flex-col select-none",
  dropdownList:
    "absolute top-full mt-1 w-full max-h-48 overflow-y-auto bg-[#0a0a0a] border border-emerald-900/60 z-10 shadow-[0_10px_30px_rgba(0,0,0,0.5)] animate-[flicker_0.2s_ease-in-out]",
  selectField:
    "relative truncate text-left bg-black text-emerald-500 border border-emerald-900/60 px-4 py-2 pr-8 outline-none font-mono text-xs tracking-widest uppercase focus:border-emerald-600 cursor-pointer transition-all duration-200 hover:bg-emerald-500 hover:text-black",
  option:
    "px-4 py-2 font-mono text-[11px] tracking-widest uppercase cursor-pointer text-emerald-500 hover:bg-emerald-500 hover:text-black transition-colors duration-150 border-b border-emerald-900/10 last:border-0",
};
