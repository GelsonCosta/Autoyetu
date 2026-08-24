import os
from pathlib import Path

def merge_orchestrator_files(orchestrator_dir: str, output_file: str):
    """
    Finds all .go and .html files in the orchestrator directory recursively,
    merges them into a single Markdown file with relative paths as section headers.
    """
    orchestrator_path = Path(orchestrator_dir).resolve()
    project_root = orchestrator_path.parent.parent.parent
    
    if not orchestrator_path.exists():
        print(f"Error: Directory '{orchestrator_path}' does not exist.")
        return

    orchestrator_files = []
    for root, dirs, files in os.walk(orchestrator_path):
        # Ignore hidden folders (like .git, .vscode) and vendor directory if present
        dirs[:] = [d for d in dirs if not d.startswith('.') and d not in ('vendor', 'node_modules')]
        for file in files:
            if file.endswith('.go') or file.endswith('.html'):
                full_path = Path(root) / file
                orchestrator_files.append(full_path)

    # Sort files alphabetically by relative path
    orchestrator_files.sort(key=lambda p: p.relative_to(project_root))

    with open(output_file, 'w', encoding='utf-8') as outfile:
        outfile.write(f"# Merged Orchestrator Files\n\n")
        outfile.write(f"Total files: {len(orchestrator_files)}\n\n---\n\n")

        for file_path in orchestrator_files:
            rel_path = file_path.relative_to(project_root).as_posix()
            outfile.write(f"## `{rel_path}`\n\n")
            
            ext = file_path.suffix.lower()
            if ext == '.go':
                outfile.write("```go\n")
            elif ext == '.html':
                outfile.write("```html\n")
            else:
                outfile.write("```\n")
            
            try:
                content = file_path.read_text(encoding='utf-8', errors='replace')
                outfile.write(content)
                if not content.endswith('\n'):
                    outfile.write('\n')
            except Exception as e:
                outfile.write(f"// Error reading file: {e}\n")
                
            outfile.write("```\n\n---\n\n")

    print(f"Done! Merged {len(orchestrator_files)} files into '{output_file}'.")

if __name__ == "__main__":
    current_dir = Path(__file__).parent.resolve()
    orchestrator_folder = current_dir / "backend" / "internal" / "orchestrator"
    output_markdown = current_dir / "orchestrator_code.md"
    
    merge_orchestrator_files(str(orchestrator_folder), str(output_markdown))
