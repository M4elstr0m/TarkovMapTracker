import { modalStyles } from "@components/common/modalStyles";

function ModalHeader({ icon: Icon, stamp, title }) {
  return (
    <div className={modalStyles.header}>
      <div className="flex items-center gap-2">
        <Icon size={14} className="text-emerald-800" />
        <span className={modalStyles.statusStamp}>{stamp}</span>
      </div>
      <h2 className={modalStyles.title}>{title}</h2>
    </div>
  );
}

export default ModalHeader;
