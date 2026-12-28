import { useEffect, useRef } from "react";

const VIEWPORT_MARGIN = "25%";

let observer;

const getObserver = () =>
  (observer ??= new IntersectionObserver(
    (entries) =>
      entries.forEach(({ target, isIntersecting }) =>
        target.classList.toggle("poi-culled", !isIntersecting),
      ),
    { rootMargin: VIEWPORT_MARGIN },
  ));

export function useViewportCulling() {
  const elementRef = useRef(null);

  useEffect(() => {
    const element = elementRef.current;
    if (!element) return;

    getObserver().observe(element);

    return () => getObserver().unobserve(element);
  }, []);

  return elementRef;
}
