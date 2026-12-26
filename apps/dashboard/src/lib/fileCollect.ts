export interface CollectedFile {
  path: string;
  file: File;
}

export async function collectFromFileList(files: FileList): Promise<CollectedFile[]> {
  const result: CollectedFile[] = [];
  for (let i = 0; i < files.length; i++) {
    const file = files[i];
    const relPath =
      (file as unknown as { webkitRelativePath?: string }).webkitRelativePath || file.name;
    result.push({ path: relPath, file });
  }
  return result;
}

interface FileSystemEntryLike {
  isFile: boolean;
  isDirectory: boolean;
  name: string;
  file: (resolve: (file: File) => void, reject: (err: unknown) => void) => void;
  createReader: () => {
    readEntries: (
      resolve: (entries: FileSystemEntryLike[]) => void,
      reject: (err: unknown) => void
    ) => void;
  };
}

export async function collectFromDataTransfer(items: DataTransferItemList): Promise<CollectedFile[]> {
  const result: CollectedFile[] = [];

  async function traverse(entry: FileSystemEntryLike, path: string): Promise<void> {
    if (entry.isFile) {
      const file: File = await new Promise((resolve, reject) => entry.file(resolve, reject));
      result.push({ path: path + entry.name, file });
    } else if (entry.isDirectory) {
      const reader = entry.createReader();
      const children: FileSystemEntryLike[] = await new Promise((resolve, reject) =>
        reader.readEntries(resolve, reject)
      );
      for (const child of children) {
        await traverse(child, path + entry.name + "/");
      }
    }
  }

  const entries: FileSystemEntryLike[] = [];
  for (let i = 0; i < items.length; i++) {
    const getAsEntry = (items[i] as unknown as { webkitGetAsEntry?: () => FileSystemEntryLike })
      .webkitGetAsEntry;
    const entry = getAsEntry ? getAsEntry.call(items[i]) : null;
    if (entry) entries.push(entry);
  }

  for (const entry of entries) {
    await traverse(entry, "");
  }

  return result;
}
