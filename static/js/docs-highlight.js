import hljs from "./hljs/core-6zmde0z7.js";
import bash from "./hljs/bash-gp56fg9f.js";

hljs.registerLanguage("bash", bash);

function highlight(root = document) {
	for (const block of root.querySelectorAll("pre code.language-bash:not([data-highlighted])")) {
		hljs.highlightElement(block);
	}
}

highlight();
document.body.addEventListener("htmx:load", (event) => highlight(event.target));
