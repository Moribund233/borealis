import { useParams } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { motion } from 'framer-motion';
import { Calendar, CheckCircle2, Clock, Copy, Lightbulb } from 'lucide-react';
import { fetchPost } from '../services/api';
import ArticleSkeleton from '../components/skeleton/ArticleSkeleton';
import Breadcrumb from '../components/ui/Breadcrumb';
import Tag from '../components/ui/Tag';

const fadeUp = {
  initial: { opacity: 0, y: 10 },
  animate: { opacity: 1, y: 0, transition: { duration: 0.4 } },
};

export default function Article() {
  const { slug } = useParams<{ slug: string }>();
  const { data: post, isLoading } = useQuery({
    queryKey: ['post', slug],
    queryFn: () => fetchPost(slug ?? ''),
    enabled: !!slug,
  });

  if (isLoading) {
    return (
      <div>
        <Breadcrumb items={[
          { label: '~/blog', path: '/' },
          { label: 'posts', path: '/' },
          { label: '...' },
        ]} />
        <ArticleSkeleton />
      </div>
    );
  }

  if (!post) {
    return (
      <div className="text-center py-20 text-text-dim">
        <div className="text-4xl mb-4">404</div>
        <div>Article not found</div>
      </div>
    );
  }

  return (
    <motion.div variants={{ animate: { transition: { staggerChildren: 0.1 } } }} initial="initial" animate="animate">
      <motion.div variants={fadeUp}>
        <Breadcrumb items={[
          { label: '~/blog', path: '/' },
          { label: 'posts', path: '/' },
          { label: post.slug },
        ]} />
      </motion.div>

      <motion.article variants={fadeUp}>
        <header className="mb-8 border-b border-border pb-6">
          <div className="flex gap-4 text-xs text-text-dim mb-3 flex-wrap items-center">
            <span className="text-purple">ln:{post.num}</span>
            <span className="flex items-center gap-1"><Calendar className="w-3 h-3" /> {post.date}</span>
            <span className="text-yellow flex items-center gap-1"><Clock className="w-3 h-3" /> {post.readTime}</span>
            <span className="text-green flex items-center gap-1"><CheckCircle2 className="w-3 h-3" /> published</span>
          </div>
          <h1 className="font-sans text-xl sm:text-2xl md:text-4xl font-bold leading-tight mb-4 bg-gradient-to-r from-cyan to-purple bg-clip-text text-transparent break-words">
            {post.title}
          </h1>
          <div className="flex gap-1.5 flex-wrap">
            {post.tags.map(t => (
              <Tag key={t.label} label={t.label} className={t.className} />
            ))}
          </div>
        </header>

        <div className="font-sans text-base leading-relaxed text-text max-w-[720px] w-full article-body break-words">
          <p>
            历时 6 个月，我用 <span className="text-cyan">Go</span> + <span className="text-cyan">etcd</span> +{' '}
            <span className="text-cyan">gRPC</span> 实现了一个支持百万级并发的调度引擎。本文是这个系列的第 7 篇——聊聊我在生产环境踩过的坑，以及那些教科书不会告诉你的事。
          </p>

          <h2 className="font-mono text-xl font-bold mt-10 mb-4 pb-2 border-b border-border text-cyan flex items-center gap-2">
            <span className="text-purple text-lg">{'//'}</span>背景与动机
          </h2>
          <p>在微服务架构中，定时任务和异步工作流是不可避免的基础设施。Cron 在单机上够用，但当你的集群有 50+ 节点时，分布式调度就成了必修课。</p>
          <p>我们的业务场景包括：</p>
          <ul className="ml-6 mb-4">
            <li className="mb-2 marker:text-cyan">每日 2000 万+ 的定时任务触发（报表、数据同步、缓存预热）</li>
            <li className="mb-2 marker:text-cyan">DAG 工作流编排（ETL 流水线、模型训练）</li>
            <li className="mb-2 marker:text-cyan">故障自愈与任务重试（指数退避 + 死信队列）</li>
          </ul>

          <blockquote className="border-l-3 border-purple py-4 px-5 my-6 bg-purple/5 rounded-r-lg italic text-text-dim">
            "Distributed systems are distinguished from traditional systems by three characteristics: concurrency, lack of a global clock, and independent failure." — <strong className="text-purple not-italic">Martin Kleppmann</strong>
          </blockquote>

          <h2 className="font-mono text-xl font-bold mt-10 mb-4 pb-2 border-b border-border text-cyan flex items-center gap-2">
            <span className="text-purple text-lg">{'//'}</span>架构设计
          </h2>
          <p>整体架构采用 <span className="text-purple">Leader-Follower</span> 模式，通过 etcd 实现领导者选举和任务分片。</p>

          <div className="bg-surface-2 border border-border rounded-lg my-6 overflow-hidden">
            <div className="bg-surface-3 px-4 py-1.5 font-mono text-[11px] text-text-dim border-b border-border flex items-center gap-2">
              <div className="flex gap-1"><div className="w-2 h-2 rounded-full bg-[#ff5f57]" /><div className="w-2 h-2 rounded-full bg-[#febc2e]" /><div className="w-2 h-2 rounded-full bg-[#28c840]" /></div>
              <span className="ml-auto text-purple">scheduler.go</span>
              <span className="cursor-pointer hover:text-cyan"><Copy className="w-4 h-4" /></span>
            </div>
            <pre className="p-4 font-mono text-[13px] leading-relaxed overflow-x-auto text-text">{`// Scheduler 是分布式调度器的核心结构
type Scheduler struct {
    client    *etcd.Client
    executor  Executor
    store     JobStore
    mu         sync.RWMutex
    leader    bool
    workers   map[string]*Worker
}

func NewScheduler(endpoints []string) (*Scheduler, error) {
    client, err := clientv3.New(clientv3.Config{
        Endpoints:   endpoints,
        DialTimeout: 5 * time.Second,
    })
    if err != nil {
        return nil, fmt.Errorf("etcd connect failed: %w", err)
    }
    return &Scheduler{
        client:  client,
        workers: make(map[string]*Worker),
    }, nil
}`}</pre>
          </div>

          <h3 className="font-mono text-lg font-semibold mt-8 mb-3 text-text">
            <span className="text-text-dim">## </span>核心组件
          </h3>
          <ul className="ml-6 mb-4">
            <li className="mb-2 marker:text-cyan"><strong className="text-text">调度器</strong> — 负责任务分发、时间轮管理、负载均衡</li>
            <li className="mb-2 marker:text-cyan"><strong className="text-text">执行器</strong> — 运行在 Worker 节点上，执行具体任务</li>
            <li className="mb-2 marker:text-cyan"><strong className="text-text">存储层</strong> — etcd 存储任务元数据和分布式锁，PostgreSQL 存储执行历史</li>
            <li className="mb-2 marker:text-cyan"><strong className="text-text">监控层</strong> — Prometheus 指标 + Grafana 面板 + 告警</li>
          </ul>

          <div className="border border-cyan/30 bg-cyan/5 rounded-lg p-4 my-6 flex gap-3 items-start">
            <Lightbulb className="text-cyan w-5 h-5 shrink-0" />
            <div>
              <strong className="text-text">设计决策：</strong>
              <span className="text-text-dim">为什么选择 etcd 而非 Redis？etcd 的 Watch 机制和 Lease 机制天然适合分布式协调，且支持 MVCC 一致性读。</span>
            </div>
          </div>

          <p className="mt-8">
            代码已开源：<a href="https://github.com" className="text-cyan underline underline-offset-2 decoration-cyan/30 hover:decoration-cyan">github.com/Moribund/scheduler</a>，欢迎 star 和 PR。
          </p>
        </div>
      </motion.article>

      {/* Article nav */}
      <motion.nav
        variants={fadeUp}
        className="grid grid-cols-1 sm:grid-cols-2 gap-4 mt-12 pt-6 border-t border-border"
      >
        <button className="text-left p-4 bg-surface-2 border border-border rounded-lg hover:border-cyan/30 hover:bg-surface-3 transition-all w-full">
          <div className="text-[10px] text-text-dim uppercase tracking-wider">← 上一篇</div>
          <div className="text-sm text-cyan mt-1 font-sans break-words">React Server Components 的真相</div>
        </button>
        <button className="text-right p-4 bg-surface-2 border border-border rounded-lg hover:border-cyan/30 hover:bg-surface-3 transition-all w-full">
          <div className="text-[10px] text-text-dim uppercase tracking-wider">下一篇 →</div>
          <div className="text-sm text-cyan mt-1 font-sans break-words">微服务的反模式与回归单体</div>
        </button>
      </motion.nav>

      {/* Author card */}
      <motion.div
        variants={fadeUp}
        className="mt-10 p-6 bg-surface-2 border border-border rounded-lg flex-col sm:flex-row sm:items-start gap-5 items-center text-center sm:text-left"
      >
        <div className="w-16 h-16 rounded-full bg-gradient-to-br from-cyan to-purple flex items-center justify-center text-2xl text-surface shrink-0">
          M
        </div>
        <div className="flex-1">
          <div className="text-base font-bold text-text font-sans">Moribund</div>
          <div className="text-xs text-cyan mt-0.5">@dev_Moribund</div>
          <div className="text-[13px] text-text-dim mt-2 leading-relaxed break-words">
            写代码 · 造轮子 · 偶尔写诗。8 年全栈 · 开源爱好者 · 远程工作者。专注于分布式系统、开发者工具和 AI 基础设施。
          </div>
        </div>
      </motion.div>

      {/* Related */}
      <motion.div variants={fadeUp} className="mt-10">
        <h3 className="text-sm text-text mb-4 font-mono flex items-center gap-2">
          <span className="text-purple">{'//'}</span>Related Posts
        </h3>
        <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
          {[
            { title: '为什么我放弃了微服务，回到模块化单体', meta: '2024-12-28 · Architecture' },
            { title: 'Kubernetes 生产环境的 10 个反模式', meta: '2024-12-02 · DevOps' },
            { title: '用 LLM 构建代码审查 Agent', meta: '2024-12-15 · AI' },
            { title: '从零设计高可用分布式缓存系统', meta: '2024-12-08 · System Design' },
          ].map(r => (
            <div key={r.title} className="bg-surface-2 border border-border rounded-lg p-4 cursor-pointer hover:border-cyan/30 hover:-translate-y-0.5 transition-all">
              <div className="text-sm text-text font-sans font-semibold mb-1 break-words">{r.title}</div>
              <div className="text-[11px] text-text-dim break-words">{r.meta}</div>
            </div>
          ))}
        </div>
      </motion.div>

      {/* Comments */}
      <motion.div variants={fadeUp} className="mt-10 pt-6 border-t border-border">
        <h3 className="text-sm text-text mb-4 font-mono flex items-center gap-2">
          <span className="text-purple">{'//'}</span>Comments (3)
        </h3>
        <div className="bg-surface-2 border border-dashed border-border rounded-lg p-8 text-center text-text-dim text-[13px] leading-relaxed">
          评论区加载中……<br />
          <span className="text-xs">集成 GitHub Discussions 作为评论系统</span>
        </div>
      </motion.div>
    </motion.div>
  );
}
