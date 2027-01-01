import { useState } from 'react';
import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import CodeBlock from 'components/CodeBlock/CodeBlock';

interface SettingsYamlProps {
	/** Only admins get it. */
	yaml?: string;
}

function SettingsYaml({ yaml }: SettingsYamlProps): JSX.Element | null {
	const [isOpen, setIsOpen] = useState(false);
	if (!yaml) {
		return null;
	}
	return (
		<>
			<Button
				variant="ghost"
				color="secondary"
				size="sm"
				onClick={(): void => setIsOpen(true)}
				testId="review-yaml"
			>
				View YAML
			</Button>
			{isOpen && (
				<Dialog
					open
					title="Settings of the collectors"
					description="They name secret files, never their contents."
					width="wide"
					onClose={(): void => setIsOpen(false)}
					testId="version-yaml"
				>
					<CodeBlock code={yaml} language="yaml" />
				</Dialog>
			)}
		</>
	);
}

export default SettingsYaml;
