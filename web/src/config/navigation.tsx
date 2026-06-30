import { FileText, Mail, Rss } from 'lucide-react';

export const ROUTES = {
  HOME: '/',
  ABOUT: '/about',
  ARTICLE: '/article/:slug',
  ARCHIVE: '/archive',
  PROJECTS: '/projects',
} as const;

export const NAV = {
  EXPLORER: [
    { label: 'posts/', icon: <FileText className="w-4 h-4" />, badge: '42', path: ROUTES.HOME },
    { label: 'projects/', icon: <FileText className="w-4 h-4" />, badge: '12', path: ROUTES.PROJECTS },
    { label: 'snippets/', icon: <FileText className="w-4 h-4" />, badge: 'NEW', path: '#' },
    { label: 'talks/', icon: <FileText className="w-4 h-4" />, badge: null, path: '#' },
  ],
  CATEGORIES: [
    { label: 'Frontend', color: '#00d4ff', count: 18 },
    { label: 'Backend', color: '#05ffa1', count: 14 },
    { label: 'DevOps', color: '#b967ff', count: 6 },
      { label: 'AI / ML', color: '#ff6b9d', count: 5, isNew: true },
    { label: 'System Design', color: '#ffcb6b', count: 8 },
    { label: 'Career', color: '#ff9f43', count: 3 },
  ],
  ARCHIVE_LINKS: [
    { label: '2025', count: 7 },
    { label: '2024', count: 21 },
    { label: '2023', count: 14 },
  ],
  LINKS: [
    { label: 'about.md', icon: <FileText className="w-4 h-4" />, path: ROUTES.ABOUT },
    { label: 'contact.sh', icon: <Mail className="w-4 h-4" />, path: '#' },
    { label: 'rss.xml', icon: <Rss className="w-4 h-4" />, path: '#' },
  ],
} as const;
