import { useState, useEffect } from "react";

const ENTER_DELAY_MS = 50;
const EXIT_DURATION_MS = 500;

export function useModalTransition(onClosed) {
  // Animation states
  const [isEntering, setIsEntering] = useState(false);
  const [isClosing, setIsClosing] = useState(false);

  // Opening animation on mount (Matching Base Logic)
  useEffect(() => {
    const timer = setTimeout(() => setIsEntering(true), ENTER_DELAY_MS);
    return () => clearTimeout(timer);
  }, []);

  // Handle the closing sequence (Matching Base Logic)
  const close = () => {
    setIsClosing(true);
    // Wait for the 500ms transition (defined in S.layout.container) to finish
    setTimeout(onClosed, EXIT_DURATION_MS);
  };

  return { isVisible: isEntering && !isClosing, close };
}
