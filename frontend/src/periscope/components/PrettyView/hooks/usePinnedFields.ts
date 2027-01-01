import { useCallback, useEffect, useMemo, useState } from 'react';
import getLocalStorageKey from 'api/browser/localstorage/get';
import setLocalStorageKey from 'api/browser/localstorage/set';

import {
	deserializeKeyPath,
	keyPathToDisplayString,
	resolveValueByKeys,
	serializeKeyPath,
} from '../utils';

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type AnyRecord = Record<string, any>;

const STORAGE_PREFIX = 'pinnedFields';

function loadFromStorage(storageKey: string): string[] {
	try {
		const stored = getLocalStorageKey(storageKey);
		return stored ? JSON.parse(stored) : [];
	} catch {
		return [];
	}
}

function saveToStorage(storageKey: string, keys: string[]): void {
	setLocalStorageKey(storageKey, JSON.stringify(keys));
}

export interface PinnedEntry {
	serializedKey: string;
	/** Key of the entry in `pinnedData`. */
	dataKey: string;
	displayKey: string;
	forwardPath: (string | number)[];
	value: unknown;
}

export interface UsePinnedFieldsReturn {
	isPinned: (serializedKey: string) => boolean;
	togglePin: (forwardPath: (string | number)[]) => void;
	pinnedEntries: PinnedEntry[];
	pinnedData: AnyRecord;
	pinnedByDataKey: Map<string, PinnedEntry>;
}

export interface UsePinnedFieldsOptions {
	/**
	 * Initial / controlled list of serialized key paths.
	 * When provided, overrides the default localStorage read.
	 */
	value?: string[];
	/**
	 * Called whenever the pin set changes. When provided, the caller is
	 * responsible for persistence (e.g. backend user preference).
	 */
	onChange?: (next: string[]) => void;
}

/**
 * Persistence behavior:
 * - Controlled (`options.value`/`options.onChange` provided) → caller drives
 *   state and persistence. localStorage is not touched, regardless of
 *   `drawerKey`.
 * - Uncontrolled with `drawerKey` → reads/writes `pinnedFields:${drawerKey}`
 *   in localStorage.
 * - Uncontrolled without `drawerKey` → in-memory only (no persistence).
 */
function usePinnedFields(
	data: AnyRecord,
	drawerKey?: string,
	options?: UsePinnedFieldsOptions,
): UsePinnedFieldsReturn {
	const controlledValue = options?.value;
	const onChange = options?.onChange;
	const isControlled = controlledValue !== undefined || onChange !== undefined;
	const storageKey =
		!isControlled && drawerKey ? `${STORAGE_PREFIX}:${drawerKey}` : null;

	const [pinnedSerializedKeys, setPinnedSerializedKeys] = useState<Set<string>>(
		() => {
			if (controlledValue) {
				return new Set(controlledValue);
			}
			if (storageKey) {
				return new Set(loadFromStorage(storageKey));
			}
			return new Set();
		},
	);

	// Sync state with the controlled value when it changes externally.
	useEffect(() => {
		if (controlledValue) {
			setPinnedSerializedKeys(new Set(controlledValue));
		}
	}, [controlledValue]);

	const togglePin = useCallback(
		(forwardPath: (string | number)[]): void => {
			const serialized = serializeKeyPath(forwardPath);
			setPinnedSerializedKeys((prev) => {
				const next = new Set(prev);
				if (next.has(serialized)) {
					next.delete(serialized);
				} else {
					next.add(serialized);
				}
				const arr = Array.from(next);
				if (storageKey) {
					saveToStorage(storageKey, arr);
				}
				if (onChange) {
					onChange(arr);
				}
				return next;
			});
		},
		[storageKey, onChange],
	);

	const isPinned = useCallback(
		(serializedKey: string): boolean => pinnedSerializedKeys.has(serializedKey),
		[pinnedSerializedKeys],
	);

	const pinnedEntries = useMemo((): PinnedEntry[] => {
		const usedKeys = new Set<string>();
		return (
			Array.from(pinnedSerializedKeys)
				.map((serializedKey) => {
					const forwardPath = deserializeKeyPath(serializedKey);
					if (!forwardPath) {
						return null;
					}
					return {
						serializedKey,
						displayKey: keyPathToDisplayString(
							[...forwardPath].reverse() as readonly (string | number)[],
						),
						forwardPath,
						value: resolveValueByKeys(data, forwardPath),
					};
				})
				.filter(
					(entry): entry is Omit<PinnedEntry, 'dataKey'> =>
						entry !== null && entry.value !== undefined,
				)
				// The key `a.b` and the key `b` in `a` have the same display key.
				.map((entry) => {
					let dataKey = entry.displayKey;
					for (let copy = 2; usedKeys.has(dataKey); copy += 1) {
						dataKey = `${entry.displayKey} (${copy})`;
					}
					usedKeys.add(dataKey);
					return { ...entry, dataKey };
				})
		);
	}, [pinnedSerializedKeys, data]);

	// Flat object for the pinned JSONTree
	const pinnedData = useMemo(
		() =>
			Object.fromEntries(
				pinnedEntries.map((entry) => [entry.dataKey, entry.value]),
			),
		[pinnedEntries],
	);

	const pinnedByDataKey = useMemo(
		() => new Map(pinnedEntries.map((entry) => [entry.dataKey, entry])),
		[pinnedEntries],
	);

	return {
		isPinned,
		togglePin,
		pinnedEntries,
		pinnedData,
		pinnedByDataKey,
	};
}

export default usePinnedFields;
