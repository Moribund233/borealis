export interface Post {
  id: string;
  slug: string;
  num: string;
  title: string;
  excerpt: string;
  date: string;
  readTime: string;
  tags: Tag[];
  published: boolean;
  content?: string;
}

export interface Tag {
  label: string;
  className: string;
}

export interface Project {
  id: string;
  name: string;
  description: string;
  stars: number;
  language: string;
  langColor: string;
  tags: Tag[];
  icon: React.ReactNode;
  iconGradient: string;
  featured?: boolean;
  updatedAt?: string;
  links?: { label: React.ReactNode; url: string }[];
}

export interface ArchiveYear {
  year: number;
  months: ArchiveMonth[];
}

export interface ArchiveMonth {
  month: string;
  entries: ArchiveEntry[];
}

export interface ArchiveEntry {
  date: string;
  title: string;
  tags: Tag[];
  readTime: string;
  dotColor: string;
}
