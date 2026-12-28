import { cn } from "@/utils/cn";

function ActionButton({ icon: Icon, iconClass, label, onClick, isActive }) {
  return (
    <button
      onClick={onClick}
      className={cn(S.actionBtn, isActive && S.activeBtn)}
    >
      <Icon size={14} className={cn(S.iconSpacing, iconClass)} />
      <span className={S.btnLabel}>{label}</span>
    </button>
  );
}

export default ActionButton;

export const actionIconClasses = {
  spin: "shrink-0 transition-transform duration-500 ease-in-out group-hover:rotate-[-180deg]",
  pulse:
    "shrink-0 transition-all duration-300 group-hover:scale-125 group-hover:brightness-125",
};

const S = {
  actionBtn:
    "group flex items-center justify-start gap-3 px-4 py-2 w-44 bg-black/68 border border-emerald-900/60 text-emerald-500 transition-all duration-200 hover:bg-emerald-500 hover:text-black font-mono cursor-pointer active:scale-95",
  activeBtn: "bg-emerald-500 text-black",
  btnLabel: "text-[11px] font-bold tracking-[0.2em] uppercase",
  iconSpacing: "opacity-80 group-hover:opacity-100",
};
