import { useState } from 'react';
import { Button } from '@signozhq/ui/button';
import { Dialog } from '@signozhq/ui/dialog';
import type { CollectorSource } from 'api/collectors';
import CodeBlock from 'components/CodeBlock/CodeBlock';

interface SourceYamlProps {
	source: CollectorSource;
}

function SourceYaml({ source }: SourceYamlProps): JSX.Element | null {
	const [isOpen, setIsOpen] = useState(false);
	if (!source.yaml) {
		return null;
	}
	return (
		<>
			<Button
				variant="ghost"
				color="secondary"
				size="sm"
				onClick={(): void => setIsOpen(true)}
				testId="source-yaml"
			>
				View YAML
			</Button>
			{isOpen && (
				<Dialog
					open
					title={`YAML of ${source.name}`}
					width="wide"
					onClose={(): void => setIsOpen(false)}
					testId="source-yaml-dialog"
				>
					<CodeBlock code={source.yaml} language="yaml" />
				</Dialog>
			)}
		</>
	);
}

export default SourceYaml;
