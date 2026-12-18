import { Square, SquareCheck } from "lucide-react";

export default function CheckBox({
	checked,
	onChange
}: {
	checked: boolean;
	onChange: () => void;
}) {
	return (
		<div
			onClick={(e) => {
				onChange();
				e.stopPropagation();
			}}
		>
			{checked ? <SquareCheck color="#ddd" /> : <Square color="#999" />}
		</div>
	);
}
