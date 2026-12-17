import './HelloWorld.css'

function HelloWorld() {
    return (
        <div>
            <HeaderHelloWorld text="Hello World!" />
            <ParagraphHelloWorld text="Day 3 of learning ReactJS" />
        </div>
    )
}

export function HeaderHelloWorld({ text }: { text: string }) {
    return (
        <h1 className="title">
            {text}
        </h1>
    )
}

function ParagraphHelloWorld({ text }: { text: string }) {
    return (
        <p className='content'>
            {text}
        </p>
    )
}

export default HelloWorld