import os
from pathlib import Path

def merge_frontend_files(frontend_dir: str, output_file: str):
    """
    Finds main .ts and .tsx files in the frontend directory recursively,
    excluding dependencies (node_modules), Next.js build output (.next),
    installed shadcn components (components/ui), and other non-relevant files.
    Merges them into a single Markdown file with relative paths as section headers.
    """
    frontend_path = Path(frontend_dir).resolve()
    project_root = frontend_path.parent
    
    if not frontend_path.exists():
        print(f"Error: Directory '{frontend_path}' does not exist.")
        return

    # Directory names to completely ignore anywhere in frontend
    EXCLUDE_DIR_NAMES = {
        'node_modules',
        '.next',
        '.git',
        '.vscode',
        'public',
        'out',
        'build',
        'dist',
        'coverage',
    }

    # Specific relative paths (posix format relative to frontend_dir) to ignore
    # e.g., components/ui for installed shadcn components
    EXCLUDE_REL_PATHS = {
        'components/ui',
    }

    # Specific files to ignore
    EXCLUDE_FILES = {
        'next-env.d.ts',
    }

    ts_files = []
    for root, dirs, files in os.walk(frontend_path):
        rel_root = Path(root).relative_to(frontend_path)
        
        # Modify dirs in-place to prune unwanted subdirectories
        filtered_dirs = []
        for d in dirs:
            if d.startswith('.') or d in EXCLUDE_DIR_NAMES:
                continue
            rel_dir_posix = (rel_root / d).as_posix()
            if rel_dir_posix in EXCLUDE_REL_PATHS:
                continue
            filtered_dirs.append(d)
        dirs[:] = filtered_dirs

        for file in files:
            if file in EXCLUDE_FILES or file.endswith('.d.ts'):
                continue
                
            if file.endswith('.ts') or file.endswith('.tsx'):
                full_path = Path(root) / file
                ts_files.append(full_path)

    # Sort files alphabetically by relative path
    ts_files.sort(key=lambda p: p.relative_to(project_root))

    with open(output_file, 'w', encoding='utf-8') as outfile:
        outfile.write(f"# Merged Frontend TS/TSX Files\n\n")
        outfile.write(f"Total files: {len(ts_files)}\n\n---\n\n")

        for file_path in ts_files:
            rel_path = file_path.relative_to(project_root).as_posix()
            ext = file_path.suffix.lstrip('.')
            lang = 'tsx' if ext == 'tsx' else 'typescript'

            outfile.write(f"## `{rel_path}`\n\n")
            outfile.write(f"```{lang}\n")
            
            try:
                content = file_path.read_text(encoding='utf-8', errors='replace')
                outfile.write(content)
                if not content.endswith('\n'):
                    outfile.write('\n')
            except Exception as e:
                outfile.write(f"// Error reading file: {e}\n")
                
            outfile.write("```\n\n---\n\n")

    print(f"Done! Merged {len(ts_files)} frontend files into '{output_file}'.")

if __name__ == "__main__":
    current_dir = Path(__file__).parent.resolve()
    frontend_folder = current_dir / "frontend"
    output_markdown = current_dir / "frontend_code_v2.md"
    
    merge_frontend_files(str(frontend_folder), str(output_markdown))
