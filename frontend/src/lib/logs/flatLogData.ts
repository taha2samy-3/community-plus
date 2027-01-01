import { defaultTo } from 'lodash-es';
import { ILog } from 'types/api/logs/log';

export function FlatLogData(log: ILog): Record<string, string> {
	const flattenLogObject: Record<string, string> = {};

	Object.keys(log).forEach((key: string): void => {
		if (typeof log[key as never] !== 'object') {
			flattenLogObject[key] = log[key as never];
		} else {
			Object.keys(defaultTo(log[key as never], {})).forEach((childKey) => {
				flattenLogObject[childKey] = log[key as never][childKey];
			});
		}
	});
	return flattenLogObject;
}

function getValueAtPath(source: unknown, key: string): unknown {
	return key.split('.').reduce<unknown>((acc, segment) => {
		if (acc && typeof acc === 'object' && !Array.isArray(acc)) {
			return (acc as Record<string, unknown>)[segment];
		}
		return undefined;
	}, source);
}

const BUCKETS_BY_CONTEXT: Record<string, RegExp | undefined> = {
	attribute: /^attributes/,
	resource: /^resources?(_|$)/,
};

// Resolve one field for a log list format. A column of an attribute or a resource reads
// only that, because others can have the same name. For the rest, a JSON body is checked first (use_json_body
// only), splitting the key on `.`; then FlatLogData (attributes/resources/scope/top-level);
// then the dotted path from the log root, for nested objects such as `scope.name`.
export function getLogFieldValue(
	log: ILog,
	fieldName: string,
	isBodyJsonEnabled: boolean,
	fieldContext?: string,
): unknown {
	const bucketName = BUCKETS_BY_CONTEXT[fieldContext ?? ''];
	if (bucketName) {
		return Object.entries(log)
			.filter(([key]) => bucketName.test(key))
			.map(
				([, bucket]) =>
					(bucket as Record<string, unknown> | null)?.[fieldName] ??
					getValueAtPath(bucket, fieldName),
			)
			.find((value) => value !== undefined);
	}

	if (isBodyJsonEnabled && log.body && typeof log.body === 'object') {
		const bodyValue = getValueAtPath(log.body, fieldName);
		if (bodyValue !== undefined) {
			return bodyValue;
		}
	}
	const flatValue = FlatLogData(log)[fieldName];
	if (flatValue !== undefined) {
		return flatValue;
	}
	return getValueAtPath(log, fieldName);
}
