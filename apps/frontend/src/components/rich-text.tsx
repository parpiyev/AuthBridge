import { Fragment, type ReactNode } from 'react';

type RichTextPropsType = { text: string; values: Record<string, ReactNode> };

// A dictionary text whose {placeholders} are links or bold words: their order differs by language.
export function RichText({ text, values }: RichTextPropsType) {
  return text
    .split(/\{(\w+)\}/)
    .map((part, index) => <Fragment key={index}>{index % 2 === 1 ? values[part] : part}</Fragment>);
}
