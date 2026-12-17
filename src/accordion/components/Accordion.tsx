import { useState } from "react"
import AccordionList from "./AccordionList"

export type AccordionItem = {
    id: number
    title: string
    content: string
    isOpen: boolean
}

function Accordion() {
    const [items, setOpen] = useState<AccordionItem[]>([
        {
            id: 0,
            title: "What is Github and how does it work?",
            content: "GitHub is the home for all developers—a platform where you can share code, contribute to open source projects, or even automate your workflow with tools like GitHub Actions and Packages. If you’re just getting started with GitHub, you may know us best as a place for version control and collaboration.",
            isOpen: false
        },
        {
            id: 1,
            title: "How do I see GitHub's availability?",
            content: "Check our real-time status report",
            isOpen: false
        },
        {
            id: 2,
            title: "Why is GitHub so popular?",
            content: "GitHub is built by developers for developers, and we’re proud to be home to the world’s largest open source community. With 50 million developers and millions more open source projects, GitHub has become the go-to place to collaborate and build software together.",
            isOpen: false
        },
    ])

    const handleOnClick = (id: number) => {
        setOpen((prev) =>
            prev.map((item) =>
                item.id === id ? { ...item, isOpen: !item.isOpen } : item
            )
        )
    }

    return (
        <AccordionList items={items} onClick={handleOnClick} />
    )
}

export default Accordion