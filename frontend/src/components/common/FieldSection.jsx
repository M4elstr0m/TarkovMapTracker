import { modalStyles } from "@components/common/modalStyles";

function FieldSection({ icon: Icon, label, children }) {
  return (
    <div className="flex flex-col">
      <div className="flex items-center gap-2 mb-1">
        <Icon size={10} className="text-emerald-900" />
        <h3 className={modalStyles.label}>{label}</h3>
      </div>
      {children}
    </div>
  );
}

export default FieldSection;
