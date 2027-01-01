import { Plug, Terminal } from '@signozhq/icons';
import dockerUrl from '@/assets/Logos/docker.svg';
import kubernetesUrl from '@/assets/Logos/kubernetes.svg';
import windowsUrl from '@/assets/Logos/windows.svg';

import type { Platform } from '../../install/command';
import { PLATFORMS } from '../../install/command';

import styles from './AddCollectors.module.scss';

const LOGOS: Partial<Record<Platform, string>> = {
	kubernetes: kubernetesUrl,
	docker: dockerUrl,
	windows: windowsUrl,
};

interface PlatformPickerProps {
	value: Platform;
	onChange: (platform: Platform) => void;
}

function PlatformPicker({ value, onChange }: PlatformPickerProps): JSX.Element {
	return (
		<div
			className={styles.platforms}
			role="radiogroup"
			aria-label="Where they run"
		>
			{PLATFORMS.map(({ value: platform, label }) => (
				<button
					key={platform}
					type="button"
					role="radio"
					aria-checked={platform === value}
					className={styles.platform}
					onClick={(): void => onChange(platform)}
					data-testid={`platform-${platform}`}
				>
					{LOGOS[platform] && (
						<img src={LOGOS[platform]} alt="" className={styles.logo} />
					)}
					{platform === 'linux' && <Terminal size={16} />}
					{platform === 'own' && <Plug size={16} />}
					{label}
				</button>
			))}
		</div>
	);
}

export default PlatformPicker;
