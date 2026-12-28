import { useLayoutEffect, useRef, useState } from "react";

// height:auto can't be transitioned, so the content is measured
function AnimatedHeight({ children }) {
  const contentRef = useRef(null);
  const [height, setHeight] = useState();

  useLayoutEffect(() => {
    const observer = new ResizeObserver(() =>
      setHeight(contentRef.current.offsetHeight),
    );
    observer.observe(contentRef.current);

    return () => observer.disconnect();
  }, []);

  return (
    <div
      className="shrink-0 overflow-hidden transition-[height] duration-300 ease-out"
      style={{ height }}
    >
      <div ref={contentRef}>{children}</div>
    </div>
  );
}

export default AnimatedHeight;
