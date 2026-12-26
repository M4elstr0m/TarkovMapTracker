import { cn } from "@/utils/cn";

function CornerAccents({ majorSize = "w-8 h-8", minorSize = "w-2 h-2" }) {
  return (
    <>
      <div className={cn(S.topLeft, majorSize)} />
      <div className={cn(S.bottomRight, majorSize)} />
      <div className={cn(S.topRight, minorSize)} />
      <div className={cn(S.bottomLeft, minorSize)} />
    </>
  );
}

export default CornerAccents;

const S = {
  topLeft: "absolute -top-0.5 -left-0.5 border-t-2 border-l-2 border-emerald-500",
  bottomRight:
    "absolute -bottom-0.5 -right-0.5 border-b-2 border-r-2 border-emerald-500",
  topRight:
    "absolute -top-0.5 -right-0.5 border-t-2 border-r-2 border-emerald-900/50",
  bottomLeft:
    "absolute -bottom-0.5 -left-0.5 border-b-2 border-l-2 border-emerald-900/50",
};
