import os
from pathlib import Path

def merge_backend_files(backend_dir: str, output_file: str):
    """
    Finds all .go and .html files in the backend directory recursively,
    merges them into a single Markdown file with relative paths as section headers.
    """
    backend_path = Path(backend_dir).resolve()
    project_root = backend_path.parent
    
    if not backend_path.exists():
        print(f"Error: Directory '{backend_path}' does not exist.")
        return

    backend_files = []
    for root, dirs, files in os.walk(backend_path):
        # Ignore hidden folders (like .git, .vscode), vendor, and integrations directories
        dirs[:] = [d for d in dirs if not d.startswith('.') and d not in ('vendor', 'integrations', 'node_modules')]
        
        # Extra safeguard: Skip if already inside an integrations path
        if 'integrations' in Path(root).parts:
            continue

        for file in files:
            if file.endswith('.go') or file.endswith('.html'):
                full_path = Path(root) / file
                backend_files.append(full_path)

    # Sort files alphabetically by relative path
    backend_files.sort(key=lambda p: p.relative_to(project_root))

    with open(output_file, 'w', encoding='utf-8') as outfile:
        outfile.write(f"# Merged Backend Files\n\n")
        outfile.write(f"Total files: {len(backend_files)}\n\n---\n\n")

        for file_path in backend_files:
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

    print(f"Done! Merged {len(backend_files)} files into '{output_file}'.")

if __name__ == "__main__":
    current_dir = Path(__file__).parent.resolve()
    backend_folder = current_dir / "backend"
    output_markdown = current_dir / "backend_code_2.md"
    
    merge_backend_files(str(backend_folder), str(output_markdown))
