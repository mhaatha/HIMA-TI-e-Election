import type { AccordionItem } from "./Accordion";

function AccordionList({ items, onClick }: { items: AccordionItem[], onClick: (id: number) => void}) {
    return (
        <ul>
            {items.map((item) => (
                <li key={item.id}>
                    <h1>{item.title} <button onClick={() => onClick(item.id)}>+</button></h1>
                    {item.isOpen && <p>{item.content}</p>}
                </li>
            ))}
        </ul>
    )
}

export default AccordionList