export function indexByFileName(modules) {
  return Object.fromEntries(
    Object.entries(modules).map(([path, url]) => [
      // Extract the filename without extension (e.g., 'extractPmc')
      path
        .split("/")
        .pop()
        .replace(/\.\w+$/, ""),
      url,
    ]),
  );
}
