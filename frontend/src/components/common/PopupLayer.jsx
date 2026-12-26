function PopupLayer({ children }) {
  return (
    <div className="fixed inset-0 z-1000 flex items-center justify-center backdrop-blur-md bg-emerald-950/10 pointer-events-auto">
      {children}
    </div>
  );
}

export default PopupLayer;
