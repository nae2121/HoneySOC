import { compactJson } from "@/lib/format";

type RawJsonViewerProps = {
  value: unknown;
};

export default function RawJsonViewer({ value }: RawJsonViewerProps) {
  return (
    <pre className="max-h-96 overflow-auto rounded-md border border-line bg-zinc-950 p-4 text-xs leading-5 text-zinc-300">
      <code>{compactJson(value)}</code>
    </pre>
  );
}
