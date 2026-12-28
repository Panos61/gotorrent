export type TorrentStatus =
  | 'connecting'
  | 'downloading'
  | 'seeding'
  | 'paused'
  | 'failed';

export type Torrent = {
  id: number;
  name: string;
  status: TorrentStatus;
  sizeBytes: number;
  downloadedBytes: number;
  // Rates are in bytes per second.
  downloadRate: number;
  uploadRate: number;
  peers: number;
  etaSeconds: number | null;
};
