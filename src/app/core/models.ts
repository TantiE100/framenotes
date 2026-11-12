export type Role = 'client' | 'editor';

export type VersionStatus = 'in_review' | 'changes_requested' | 'approved';

export type DrawTool = 'pen' | 'arrow' | 'rect';

export interface Point {
  x: number;
  y: number;
}

export interface Stroke {
  tool: DrawTool;
  color: string;
  points: Point[];
}

export interface Project {
  id: string;
  name: string;
  client: string;
  posterUrl: string;
  createdAt: string;
}

export interface Version {
  id: string;
  projectId: string;
  number: number;
  videoUrl: string;
  fps: number;
  uploadedAt: string;
  status: VersionStatus;
  decision?: { by: string; at: string };
}

export interface ReviewComment {
  id: string;
  versionId: string;
  frame: number;
  author: string;
  role: Role;
  text: string;
  createdAt: string;
  resolved: boolean;
  strokes: Stroke[];
}

export interface User {
  name: string;
  role: Role;
}
