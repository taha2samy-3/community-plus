import type { PipelineSignal, SourceKind } from 'api/collectors';

export interface SourceKindDefinition {
	kind: SourceKind;
	label: string;
	help: string;
	signal: PipelineSignal;
	/** What the addresses look like. Undefined for kinds that read where they run. */
	address?: 'host' | 'url';
	placeholder?: string;
	login?: 'optional' | 'required';
	/** A password without a user does not work. */
	needsUser?: boolean;
	/** Read again and again, and not as it is written. */
	hasInterval?: boolean;
	/** Where it works, when that is not everywhere. */
	platform?: 'kubernetes' | 'windows';
}

export const SOURCE_KINDS: SourceKindDefinition[] = [
	{
		kind: 'prometheus',
		label: 'Prometheus endpoint',
		help:
			'Reads the metrics of an address that already has them, such as /metrics',
		signal: 'metrics',
		address: 'host',
		placeholder: 'payments.prod.svc:9090',
		hasInterval: true,
	},
	{
		kind: 'host_metrics',
		label: 'Machine metrics',
		help: 'CPU, memory, disk and network of every machine with a collector',
		signal: 'metrics',
		hasInterval: true,
	},
	{
		kind: 'log_files',
		label: 'Log files',
		help: 'New lines of files on every machine with a collector',
		signal: 'logs',
	},
	{
		kind: 'windows_events',
		label: 'Windows events',
		help: 'The Application and System event logs, or others',
		signal: 'logs',
		platform: 'windows',
	},
	{
		kind: 'kubernetes_logs',
		label: 'Pod logs',
		help: 'The output of every container',
		signal: 'logs',
		platform: 'kubernetes',
	},
	{
		kind: 'kubernetes_metrics',
		label: 'Node and pod metrics',
		help: 'CPU, memory, disk and network',
		signal: 'metrics',
		hasInterval: true,
		platform: 'kubernetes',
	},
	{
		kind: 'kubernetes_events',
		label: 'Cluster events',
		help: 'Restarts, failed starts and scaling',
		signal: 'logs',
		platform: 'kubernetes',
	},
	{
		kind: 'kubernetes_cluster_metrics',
		label: 'Cluster state',
		help: 'Deployments, replicas and the conditions of nodes',
		signal: 'metrics',
		hasInterval: true,
		platform: 'kubernetes',
	},
	{
		kind: 'http_check',
		label: 'Web page check',
		help: 'Whether an address answers, and how fast',
		signal: 'metrics',
		address: 'url',
		placeholder: 'https://shop.example.com/health',
		hasInterval: true,
	},
	{
		kind: 'postgresql',
		label: 'PostgreSQL',
		help: 'Connections, commits, sizes and indexes',
		signal: 'metrics',
		address: 'host',
		placeholder: 'db.prod.svc:5432',
		login: 'required',
		hasInterval: true,
	},
	{
		kind: 'mysql',
		label: 'MySQL',
		help: 'Connections, commands, locks and buffers',
		signal: 'metrics',
		address: 'host',
		placeholder: 'db.prod.svc:3306',
		login: 'required',
		hasInterval: true,
	},
	{
		kind: 'mongodb',
		label: 'MongoDB',
		help: 'Operations, connections and memory',
		signal: 'metrics',
		address: 'host',
		placeholder: 'mongo.prod.svc:27017',
		login: 'optional',
		needsUser: true,
		hasInterval: true,
	},
	{
		kind: 'redis',
		label: 'Redis',
		help: 'Memory, clients, hits and misses',
		signal: 'metrics',
		address: 'host',
		placeholder: 'redis.prod.svc:6379',
		login: 'optional',
		hasInterval: true,
	},
	{
		kind: 'memcached',
		label: 'Memcached',
		help: 'Memory, commands and hits',
		signal: 'metrics',
		address: 'host',
		placeholder: 'memcached.prod.svc:11211',
		hasInterval: true,
	},
	{
		kind: 'rabbitmq',
		label: 'RabbitMQ',
		help: 'Messages and consumers of every queue',
		signal: 'metrics',
		address: 'url',
		placeholder: 'http://rabbitmq.prod.svc:15672',
		login: 'required',
		hasInterval: true,
	},
	{
		kind: 'elasticsearch',
		label: 'Elasticsearch',
		help: 'Health, shards, searches and memory',
		signal: 'metrics',
		address: 'url',
		placeholder: 'http://elastic.prod.svc:9200',
		login: 'optional',
		needsUser: true,
		hasInterval: true,
	},
	{
		kind: 'nginx',
		label: 'NGINX',
		help: 'Connections and requests, from its stub_status page',
		signal: 'metrics',
		address: 'url',
		placeholder: 'http://nginx.prod.svc/status',
		hasInterval: true,
	},
	{
		kind: 'apache',
		label: 'Apache',
		help: 'Requests, traffic and workers, from its server-status page',
		signal: 'metrics',
		address: 'url',
		placeholder: 'http://apache.prod.svc/server-status?auto',
		hasInterval: true,
	},
	{
		kind: 'journald',
		label: 'Systemd journal (journald)',
		help: 'Linux systemd journal entries on native Linux hosts with journalctl',
		signal: 'logs',
	},
	{
		kind: 'syslog',
		label: 'Syslog',
		help: 'Receives RFC 5424 or RFC 3164 syslog messages over UDP or TCP/TLS',
		signal: 'logs',
	},
	{
		kind: 'sql_query',
		label: 'SQL query',
		help:
			'Turns custom SQL queries against Postgres, MySQL or SQL Server into metrics',
		signal: 'metrics',
		address: 'host',
		placeholder: 'db.prod.svc:5432',
		login: 'required',
		hasInterval: true,
	},
	{
		kind: 'kafka_metrics',
		label: 'Kafka / Redpanda metrics',
		help: 'Broker, topic, partition and consumer group lag metrics',
		signal: 'metrics',
		address: 'host',
		placeholder: 'kafka-0.prod.svc:9092',
		hasInterval: true,
	},
	{
		kind: 'docker_stats',
		label: 'Docker stats',
		help: 'Container CPU, memory, network and block I/O on every Docker host',
		signal: 'metrics',
		hasInterval: true,
	},
	{
		kind: 'haproxy',
		label: 'HAProxy',
		help: 'Frontend, backend and server stats from HAProxy stats endpoint',
		signal: 'metrics',
		address: 'url',
		placeholder: 'http://haproxy.prod.svc:8404/stats',
		hasInterval: true,
	},
];

const BY_KIND = new Map(SOURCE_KINDS.map((item) => [item.kind, item]));

export function sourceKindOf(kind: SourceKind): SourceKindDefinition {
	return BY_KIND.get(kind) ?? SOURCE_KINDS[0];
}
