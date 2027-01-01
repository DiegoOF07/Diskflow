// Mirrors the JSON of internal/engine/model.
export type Kind = 'file' | 'dir' | 'link' | 'other'

/** Why an entry's on-disk size differs from its logical size (bitmask, model.Flags). */
export const Flag = { Sparse: 1, Compressed: 2, Cloud: 4 } as const

/** What an entry holds, by its extension (constants of internal/engine/audit). */
export type Category =
  | 'folder'
  | 'virtual-disk'
  | 'disk-image'
  | 'archive'
  | 'video'
  | 'image'
  | 'audio'
  | 'document'
  | 'code'
  | 'data'
  | 'executable'
  | 'other'

/** One fact of the index that points to a known item (model.Signal). */
export interface Signal {
  kind: 'name' | 'ext' | 'location' | 'child' | 'sibling'
  value: string
}

/** Which item of the audit catalog an entry is, and why (model.Known). */
export interface Known {
  id: string
  confident: boolean // false when the evidence is a single weak signal
  signals: readonly Signal[]
}

export interface Node {
  id: number
  name: string
  kind: Kind
  size: number // logical size
  diskSize: number // space allocated on disk; what the UI ranks by
  flags: number // a directory carries the union of its subtree's flags
  files: number // files in the subtree (1 for a file)
  modified: number // unix seconds; 0 if unknown
  err?: string
  category: Category
  known?: Known // set when the audit catalog recognizes it
}

export type SortKey = 'size' | 'name' | 'modified'

/** One page of a directory's children (model.ListQuery). */
export interface ListQuery {
  sort: SortKey
  desc: boolean
  offset: number
  limit: number // the backend caps it at 500
}

export interface Page {
  items: Node[]
  total: number // children in the whole directory
}

/** One search result (model.Hit). */
export interface Hit extends Node {
  parentId: number
  dir: string // absolute path of the folder that holds it
}

export interface SearchResult {
  hits: Hit[] // biggest first
  more: boolean // there were more hits than the limit
}

export interface Progress {
  files: number
  dirs: number
  bytes: number
  diskBytes: number
  errors: number
}

export type ScanStatus = 'completed' | 'cancelled' | 'failed'

export interface Summary extends Progress {
  scanId: number
  status: ScanStatus
  elapsedMs: number
  error?: string
}

/** One scan attempt as the catalog stores it (model.ScanInfo). */
export interface ScanInfo extends Progress {
  id: number
  status: ScanStatus | 'running'
  startedAt: number // unix seconds
  finishedAt: number // 0 while running
}

/** A folder of the catalog with its scans at a glance (model.RootInfo). */
export interface RootInfo {
  id: number
  name: string // the user's name for it, or the folder's own name
  path: string
  createdAt: number
  available: boolean // false if the folder is gone or its drive is disconnected
  index: ScanInfo | null // latest completed scan, the one the explorer shows
  last: ScanInfo | null // latest attempt, whatever its status
}

/** Whether a folder is being scanned: '' (no), still walking, or saving the results. */
export type ScanState = '' | 'running' | 'saving'

/** Unsubscribes an event listener. */
export type Off = () => void

/**
 * Everything the UI needs from the desktop shell. Components depend on this
 * interface, never on Wails, so tests can pass a fake and a future Wails v3
 * migration only touches the implementation. Every method rejects with a
 * BackendError (errors.ts).
 */
export interface Backend {
  /** Adds the chosen folder to the catalog; resolves to null if the user closes the dialog. */
  pickFolder(): Promise<RootInfo | null>
  listRoots(): Promise<RootInfo[]>
  getRoot(id: number): Promise<RootInfo>
  /** A blank name restores the folder's own name. */
  renameRoot(id: number, name: string): Promise<void>
  /** Takes the folder out of the catalog and deletes its scans; never touches its files. Removing it twice is not an error. */
  removeRoot(id: number): Promise<void>
  startScan(root: string): Promise<void>
  cancelScan(): Promise<void>
  /** Tells a view opened in the middle of a scan that it is running. */
  scanState(root: string): Promise<ScanState>
  /** Resolves to null if root has never been scanned. */
  root(root: string): Promise<Node | null>
  /** Up to limit children, biggest on disk first. */
  children(root: string, parentId: number, limit: number): Promise<Node[]>
  listChildren(root: string, parentId: number, q: ListQuery): Promise<Page>
  /** Entries whose name contains q, ignoring case. A newer search makes this one reject. */
  search(root: string, q: string, limit: number): Promise<SearchResult>
  /** Stops the running search, if any, so it stops holding the database. */
  cancelSearch(): Promise<void>
  /** Opens Explorer with the entry selected. Go rebuilds and checks the path; the UI only sends the id. */
  showInExplorer(root: string, id: number): Promise<void>
  /** Puts the entry's absolute path in the clipboard. */
  copyPath(root: string, id: number): Promise<void>
  /** Entries the last scan could not read, each with its folder. */
  unreadable(root: string, limit: number): Promise<SearchResult>
  /** The entries from the root down to id. */
  trail(root: string, id: number): Promise<Node[]>
  onProgress(cb: (p: Progress) => void): Off
  /** The walk is over and the results are being saved; the scan can no longer be cancelled. */
  onSaving(cb: () => void): Off
  onDone(cb: (s: Summary) => void): Off
}
