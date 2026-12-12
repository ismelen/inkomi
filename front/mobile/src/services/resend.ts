import { Alert } from 'react-native';
import { File } from 'expo-file-system';
import i18n from '../i18n/i18n';
import { formatOf, titleFromFilename } from '../models/list-item';
import { isFolder, itemsOf, LocalSource, UploadTree } from '../models/upload-tree';
import { ItemDraft, useList } from '../stores/use-list';
import { PickedFile, pickBookFiles } from './file-picker';

export interface ResendResult {
  added: number;
  /** Books that couldn't be recovered: an old library upload without md5 or a file not picked. */
  skipped: number;
}

function libraryDraft(node: LocalSource): ItemDraft | null {
  if (!node.md5) return null;
  return {
    kind: 'library',
    title: node.title,
    author: node.author,
    ext: node.ext ?? formatOf(node.filename) ?? 'epub',
    rtl: node.isRtl,
    md5: node.md5,
  };
}

/** The file as it was picked, if this device can still read it. */
function localFile(node: LocalSource): PickedFile | null {
  if (!node.uri || !node.name) return null;
  const ext = node.ext ?? formatOf(node.name);
  if (!ext) return null;
  try {
    const file = new File(node.uri);
    if (!file.exists) return null;
    return {
      uri: node.uri,
      name: node.name,
      size: file.size ?? node.size ?? 0,
      mime: node.mime ?? undefined,
      ext,
    };
  } catch {
    return null;
  }
}

function fileDraft(node: LocalSource, file: PickedFile): ItemDraft {
  return {
    kind: 'file',
    title: node.title,
    ext: file.ext,
    rtl: node.isRtl,
    uri: file.uri,
    name: file.name,
    size: file.size,
    mime: file.mime,
  };
}

function ask(title: string, message: string, confirm: string): Promise<boolean> {
  return new Promise((resolve) =>
    Alert.alert(
      title,
      message,
      [
        { text: i18n.t('common.cancel'), style: 'cancel', onPress: () => resolve(false) },
        { text: confirm, onPress: () => resolve(true) },
      ],
      { cancelable: true, onDismiss: () => resolve(false) }
    )
  );
}

/** Files picked again for the missing ones, matched by name or title. */
async function pickAgain(missing: LocalSource[]): Promise<Map<string, PickedFile>> {
  const found = new Map<string, PickedFile>();
  const names = missing.map((n) => `«${n.title}»`).join(', ');
  const confirmed = await ask(
    i18n.t('history.resendPickTitle'),
    i18n.t('history.resendPickMessage', { count: missing.length, names }),
    i18n.t('history.resendPick')
  );
  if (!confirmed) return found;

  const picked = await pickBookFiles();
  if (missing.length === 1 && picked.length === 1) {
    found.set(missing[0].id, picked[0]);
    return found;
  }
  const free = [...picked];
  for (const node of missing) {
    const i = free.findIndex(
      (f) =>
        f.name === node.name ||
        f.name === node.filename ||
        titleFromFilename(f.name).toLowerCase() === node.title.toLowerCase()
    );
    if (i >= 0) found.set(node.id, free.splice(i, 1)[0]);
  }
  return found;
}

/**
 * Adds the books of an upload back to the list, in a new group when it was a folder. Library
 * books are found again by md5; files are read from where they were picked or, when this device
 * no longer has them, picked again.
 */
export async function resend(tree: UploadTree): Promise<ResendResult> {
  const nodes = isFolder(tree) ? itemsOf(tree) : [tree.root];
  const drafts = new Map<string, ItemDraft>();
  const missing: LocalSource[] = [];

  for (const node of nodes) {
    if (node.kind === 'library') {
      const draft = libraryDraft(node);
      if (draft) drafts.set(node.id, draft);
      continue;
    }
    const file = localFile(node);
    if (file) drafts.set(node.id, fileDraft(node, file));
    else missing.push(node);
  }

  if (missing.length > 0) {
    const picked = await pickAgain(missing);
    missing.forEach((node) => {
      const file = picked.get(node.id);
      if (file) drafts.set(node.id, fileDraft(node, file));
    });
  }

  const ordered = nodes.map((n) => drafts.get(n.id)).filter((d): d is ItemDraft => !!d);
  if (ordered.length > 0) {
    useList
      .getState()
      .addDrafts(
        ordered,
        isFolder(tree)
          ? { title: tree.root.title, join: tree.root.join, rtl: tree.root.isRtl }
          : undefined
      );
  }
  return { added: ordered.length, skipped: nodes.length - ordered.length };
}
