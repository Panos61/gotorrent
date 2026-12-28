import type { Torrent } from './types';

const MB = 1_000_000;
const GB = 1_000 * MB;

export const mockTorrents: Torrent[] = [
  {
    id: 1,
    name: 'ubuntu-26.04-desktop-amd64.iso',
    status: 'downloading',
    sizeBytes: 3.1 * GB,
    downloadedBytes: 1.9 * GB,
    downloadRate: 4.2 * MB,
    uploadRate: 0.8 * MB,
    peers: 12,
    etaSeconds: 293,
  },
  {
    id: 2,
    name: 'ubuntu-26.04-desktop-arm64.iso',
    status: 'seeding',
    sizeBytes: 3.1 * GB,
    downloadedBytes: 3.1 * GB,
    downloadRate: 0,
    uploadRate: 0.8 * MB,
    peers: 5,
    etaSeconds: null,
  },
  {
    id: 3,
    name: 'debian-13.1-amd64-netinst.iso',
    status: 'paused',
    sizeBytes: 700 * MB,
    downloadedBytes: 190 * MB,
    downloadRate: 0,
    uploadRate: 0,
    peers: 0,
    etaSeconds: null,
  },
  {
    id: 4,
    name: 'archlinux-2026.12.01-x86_64.iso',
    status: 'connecting',
    sizeBytes: 1.3 * GB,
    downloadedBytes: 0,
    downloadRate: 0,
    uploadRate: 0,
    peers: 0,
    etaSeconds: null,
  },
  {
    id: 5,
    name: 'fedora-workstation-43.iso',
    status: 'failed',
    sizeBytes: 2.4 * GB,
    downloadedBytes: 0.2 * GB,
    downloadRate: 0,
    uploadRate: 0,
    peers: 0,
    etaSeconds: null,
  },
];

const downloadMB = [2.1, 2.8, 3.4, 3.1, 3.9, 4.6, 4.1, 3.6, 4.4, 4.9, 4.5, 4.2];
const uploadMB = [0.6, 0.9, 1.1, 1.0, 1.3, 1.5, 1.4, 1.2, 1.7, 1.8, 1.5, 1.6];

export const mockSpeedHistory = downloadMB.map((download, i) => ({
  secondsAgo: (downloadMB.length - 1 - i) * 5,
  download: download * MB,
  upload: uploadMB[i] * MB,
}));
