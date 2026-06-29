import type { Post, Project, ArchiveYear } from '../types';
import {
  BarChart3,
  Bot,
  ExternalLink,
  GitBranch,
  Monitor,
  Package,
  Settings,
  Star,
  Wrench,
  Zap,
} from 'lucide-react';

const sleep = (ms: number) => new Promise(resolve => setTimeout(resolve, ms));

const MOCK_POSTS: Post[] = [
  {
    id: '1',
    slug: 'distributed-scheduler',
    num: '042',
    title: '我如何用 Rust 重写 Node.js 服务，性能提升 40 倍',
    excerpt:
      '一次真实的性能优化之旅。从事件循环的瓶颈，到 Tokio 的异步模型，再到内存安全的权衡——这不是一个"Rust 银弹"的故事，而是一次工程决策的复盘。',
    date: '2025-01-18',
    readTime: '12 min',
    published: true,
    tags: [
      { label: 'Rust', className: 'rust' },
      { label: 'Node.js', className: 'node' },
      { label: 'Performance', className: '' },
    ],
  },
  {
    id: '2',
    slug: 'rsc-truth',
    num: '041',
    title: 'React Server Components 的真相：它到底解决了什么问题？',
    excerpt:
      'RSC 不是银弹。在深入生产环境一年后，我总结出了它的适用场景、陷阱，以及和传统 SSR 的本质区别。附完整架构图。',
    date: '2025-01-10',
    readTime: '18 min',
    published: true,
    tags: [
      { label: 'React', className: 'react' },
      { label: 'Next.js', className: 'ts' },
      { label: 'Architecture', className: '' },
    ],
  },
  {
    id: '3',
    slug: 'back-to-monolith',
    num: '040',
    title: '为什么我放弃了微服务，回到模块化单体',
    excerpt:
      '在经历了 18 个微服务的运维噩梦后，我做出了一个"倒退"的决定。这篇文章聊聊单体架构在 2025 年的正确打开方式。',
    date: '2024-12-28',
    readTime: '15 min',
    published: true,
    tags: [
      { label: 'Architecture', className: '' },
      { label: 'DevOps', className: 'devops' },
      { label: 'Node.js', className: 'node' },
    ],
  },
  {
    id: '4',
    slug: 'llm-code-review-agent',
    num: '039',
    title: '用 LLM 构建代码审查 Agent：从 Prompt 到 Production',
    excerpt:
      '我开源了一个基于 GPT-4 的自动 Code Review 工具，已经在 500+ PR 上验证。聊聊 Prompt Engineering、RAG、以及如何避免"AI 幻觉"。',
    date: '2024-12-15',
    readTime: '22 min',
    published: true,
    tags: [
      { label: 'LLM', className: 'ai' },
      { label: 'Python', className: 'py' },
      { label: 'Agent', className: 'devops' },
    ],
  },
  {
    id: '5',
    slug: 'k8s-antipatterns',
    num: '038',
    title: 'Kubernetes 生产环境的 10 个反模式',
    excerpt:
      '跑了 3 年 K8s 集群，我总结了最常见的 10 个坑：从资源配额到 HPA 配置，从探针设置到日志收集——每一个都是真金白银换来的教训。',
    date: '2024-12-02',
    readTime: '20 min',
    published: true,
    tags: [
      { label: 'Kubernetes', className: 'devops' },
      { label: 'SRE', className: 'devops' },
      { label: 'Architecture', className: '' },
    ],
  },
];

const MOCK_PROJECTS: Project[] = [
  {
    id: '1',
    name: 'Scheduler — 分布式任务调度引擎',
    description:
      'Go + etcd + gRPC 构建的百万级并发调度引擎。支持 Cron 表达式、DAG 工作流、指数退避重试、死信队列。已在生产环境日均调度 2100 万+ 任务。',
    stars: 1200,
    language: 'Go',
    langColor: '#00ADD8',
    tags: [
      { label: 'Go', className: 'go' },
      { label: 'etcd', className: 'devops' },
      { label: 'gRPC', className: 'devops' },
      { label: 'Docker', className: 'devops' },
    ],
    icon: <Zap className="w-6 h-6" />,
    iconGradient: 'linear-gradient(135deg,#00d4ff,#b967ff)',
    featured: true,
    updatedAt: 'Updated 3d ago',
    links: [
      { label: <><Star className="w-3 h-3" /> 1.2k</>, url: '#' },
      { label: <><GitBranch className="w-3 h-3" /> main</>, url: '#' },
      { label: <><ExternalLink className="w-3 h-3" /> Demo</>, url: '#' },
    ],
  },
  {
    id: '2',
    name: 'CodeReview Agent',
    description:
      '基于 LLM 的自动代码审查工具。集成 GitHub PR 流程，支持多语言、自定义规则和增量审查。',
    stars: 847,
    language: 'Python',
    langColor: '#3572A5',
    tags: [
      { label: 'LLM', className: 'ai' },
      { label: 'CI/CD', className: 'devops' },
      { label: 'FastAPI', className: 'py' },
    ],
    icon: <Wrench className="w-6 h-6" />,
    iconGradient: 'linear-gradient(135deg,#00d4ff,#b967ff)',
  },
  {
    id: '3',
    name: 'VitePress Blog Starter',
    description:
      '开箱即用的技术博客模板。VitePress + GitHub Pages 零成本部署，支持全文搜索、RSS 和评论。',
    stars: 623,
    language: 'TypeScript',
    langColor: '#3178c6',
    tags: [
      { label: 'VitePress', className: 'ts' },
      { label: 'Vue', className: 'react' },
    ],
    icon: <Monitor className="w-6 h-6" />,
    iconGradient: 'linear-gradient(135deg,#b967ff,#ff6b9d)',
  },
  {
    id: '4',
    name: 'DevKit CLI',
    description:
      '开发者日常工具箱 CLI。一键代码生成、Git 工作流管理、环境配置、Docker 辅助。支持插件系统。',
    stars: 512,
    language: 'Go',
    langColor: '#00ADD8',
    tags: [
      { label: 'CLI', className: 'go' },
      { label: 'DevTools', className: 'devops' },
    ],
    icon: <Settings className="w-6 h-6" />,
    iconGradient: 'linear-gradient(135deg,#05ffa1,#00d4ff)',
  },
  {
    id: '5',
    name: 'Observability Stack',
    description:
      '轻量级可观测性方案。OpenTelemetry + Prometheus + Grafana 一体化部署，含预构建面板和告警规则。',
    stars: 389,
    language: 'HCL',
    langColor: '#f18e33',
    tags: [
      { label: 'K8s', className: 'devops' },
      { label: 'Prometheus', className: 'devops' },
    ],
    icon: <BarChart3 className="w-6 h-6" />,
    iconGradient: 'linear-gradient(135deg,#ff9f43,#ff6b9d)',
  },
  {
    id: '6',
    name: 'Package Proxy',
    description:
      'npm/pip/go 模块代理缓存服务。私有仓库 + 智能缓存 + 依赖审计，提升 CI 构建速度 60%。',
    stars: 276,
    language: 'Rust',
    langColor: '#DE4C36',
    tags: [
      { label: 'Rust', className: 'rust' },
      { label: 'Proxy', className: 'devops' },
    ],
    icon: <Package className="w-6 h-6" />,
    iconGradient: 'linear-gradient(135deg,#ff6b9d,#b967ff)',
  },
  {
    id: '7',
    name: 'AI Commit',
    description:
      'AI 驱动的 Git 提交信息生成器。分析 diff 生成规范化的 Conventional Commits 信息，支持多语言。',
    stars: 198,
    language: 'Python',
    langColor: '#3572A5',
    tags: [
      { label: 'AI', className: 'ai' },
      { label: 'OpenAI', className: 'py' },
    ],
    icon: <Bot className="w-6 h-6" />,
    iconGradient: 'linear-gradient(135deg,#00d4ff,#05ffa1)',
  },
];

const MOCK_ARCHIVE: ArchiveYear[] = [
  {
    year: 2025,
    months: [
      {
        month: 'January',
        entries: [
          { date: '01-15', title: 'Building a Distributed Task Queue in Go', tags: [{ label: 'Go', className: 'go' }, { label: 'Architecture', className: '' }, { label: 'Backend', className: '' }], readTime: '12m', dotColor: 'cyan' },
          { date: '01-08', title: 'My Development Setup for 2025', tags: [{ label: 'DevOps', className: 'devops' }, { label: 'Productivity', className: '' }], readTime: '8m', dotColor: 'orange' },
          { date: '01-02', title: "Understanding Rust's Ownership Model", tags: [{ label: 'Rust', className: 'rust' }, { label: 'Backend', className: '' }], readTime: '15m', dotColor: 'orange' },
        ],
      },
    ],
  },
  {
    year: 2024,
    months: [
      {
        month: 'December',
        entries: [
          { date: '12-24', title: 'Kubernetes Monitoring with Prometheus', tags: [{ label: 'DevOps', className: 'devops' }, { label: 'Kubernetes', className: 'devops' }], readTime: '10m', dotColor: 'purple' },
          { date: '12-18', title: 'Building Real-time Apps with WebSockets', tags: [{ label: 'Node.js', className: 'node' }, { label: 'Backend', className: '' }], readTime: '14m', dotColor: 'green' },
          { date: '12-11', title: 'System Design: Rate Limiting', tags: [{ label: 'System Design', className: '' }, { label: 'Architecture', className: '' }], readTime: '11m', dotColor: 'yellow' },
          { date: '12-04', title: 'Modern CSS Layout Techniques', tags: [{ label: 'Frontend', className: '' }, { label: 'CSS', className: '' }], readTime: '9m', dotColor: 'cyan' },
        ],
      },
      {
        month: 'November',
        entries: [
          { date: '11-27', title: 'Introduction to eBPF', tags: [{ label: 'Rust', className: 'rust' }, { label: 'DevOps', className: 'devops' }], readTime: '16m', dotColor: 'orange' },
          { date: '11-20', title: 'Building CLI Tools in Go', tags: [{ label: 'Go', className: 'go' }, { label: 'DevOps', className: 'devops' }], readTime: '10m', dotColor: 'cyan' },
          { date: '11-13', title: 'React Server Components Explained', tags: [{ label: 'React', className: 'react' }, { label: 'Frontend', className: '' }], readTime: '13m', dotColor: 'purple' },
        ],
      },
      {
        month: 'October',
        entries: [
          { date: '10-30', title: 'Microservices Communication Patterns', tags: [{ label: 'System Design', className: '' }, { label: 'Architecture', className: '' }], readTime: '14m', dotColor: 'yellow' },
          { date: '10-23', title: 'WebAssembly: A Practical Guide', tags: [{ label: 'Frontend', className: '' }], readTime: '12m', dotColor: 'cyan' },
          { date: '10-16', title: 'Python Async Fundamentals', tags: [{ label: 'Python', className: 'py' }, { label: 'Backend', className: '' }], readTime: '11m', dotColor: 'green' },
        ],
      },
    ],
  },
  {
    year: 2023,
    months: [
      {
        month: 'December',
        entries: [
          { date: '12-20', title: 'Advent of Code 2023 in Rust', tags: [{ label: 'Rust', className: 'rust' }], readTime: '10m', dotColor: 'orange' },
          { date: '12-13', title: 'Year in Review: Tech Predictions', tags: [{ label: 'Career', className: '' }], readTime: '8m', dotColor: 'green' },
        ],
      },
      {
        month: 'November',
        entries: [
          { date: '11-29', title: 'Building a Compiler in Go', tags: [{ label: 'Go', className: 'go' }, { label: 'Architecture', className: '' }], readTime: '18m', dotColor: 'cyan' },
          { date: '11-15', title: 'API Gateway Patterns', tags: [{ label: 'System Design', className: '' }, { label: 'Architecture', className: '' }], readTime: '12m', dotColor: 'yellow' },
        ],
      },
    ],
  },
];

export async function fetchPosts(): Promise<Post[]> {
  await sleep(800);
  return MOCK_POSTS;
}

export async function fetchPost(slug: string): Promise<Post | null> {
  await sleep(600);
  return MOCK_POSTS.find(p => p.slug === slug) ?? null;
}

export async function fetchFeaturedPost(): Promise<Post | null> {
  await sleep(500);
  return MOCK_POSTS[0];
}

export async function fetchProjects(): Promise<Project[]> {
  await sleep(800);
  return MOCK_PROJECTS;
}

export async function fetchFeaturedProject(): Promise<Project | null> {
  await sleep(500);
  return MOCK_PROJECTS.find(p => p.featured) ?? null;
}

export async function fetchArchive(): Promise<ArchiveYear[]> {
  await sleep(800);
  return MOCK_ARCHIVE;
}
