#!/usr/bin/env python3
"""
Mermaid syntax validation script.

Usage:
    python3 mermaid_validate.py <file.mmd>
    echo "graph TD; A-->B" | python3 mermaid_validate.py --stdin
    python3 mermaid_validate.py --check-deps
    python3 mermaid_validate.py file.mmd --full --json
"""

import re
import sys
import json
import shutil
import subprocess
from pathlib import Path


DIAGRAM_TYPES = {
    'graph': r'^graph\s+(TD|TB|BT|RL|LR)',
    'flowchart': r'^flowchart\s+(TD|TB|BT|RL|LR)',
    'sequenceDiagram': r'^sequenceDiagram',
    'classDiagram': r'^classDiagram',
    'stateDiagram': r'^stateDiagram(-v2)?',
    'erDiagram': r'^erDiagram',
    'gantt': r'^gantt',
    'pie': r'^pie',
    'gitGraph': r'^gitGraph',
    'mindmap': r'^mindmap',
    'timeline': r'^timeline',
    'quadrantChart': r'^quadrantChart',
    'requirementDiagram': r'^requirementDiagram',
    'sankey-beta': r'^sankey-beta',
    'xychart-beta': r'^xychart-beta',
    'block-beta': r'^block-beta',
    'packet-beta': r'^packet-beta',
    'architecture-beta': r'^architecture-beta',
    'C4Context': r'^C4Context',
    'C4Container': r'^C4Container',
    'C4Component': r'^C4Component',
    'C4Dynamic': r'^C4Dynamic',
    'C4Deployment': r'^C4Deployment',
}


def check_dependencies():
    """Check if mermaid-cli is installed."""
    print("Checking Mermaid dependencies...")
    print()

    if shutil.which('mmdc'):
        result = subprocess.run(['mmdc', '--version'], capture_output=True, text=True)
        print(f"  mermaid-cli (mmdc): {result.stdout.strip()}")
    else:
        print("  mermaid-cli: NOT INSTALLED")
        print("    Install: npm install -g @mermaid-js/mermaid-cli")

    if shutil.which('node'):
        result = subprocess.run(['node', '--version'], capture_output=True, text=True)
        print(f"  node: {result.stdout.strip()}")
    else:
        print("  node: NOT INSTALLED")

    print()
    return shutil.which('mmdc') is not None


def detect_diagram_type(content: str) -> tuple:
    """Detect diagram type from content."""
    # Remove init directives and comments
    clean = re.sub(r'%%\{.*?\}%%', '', content, flags=re.DOTALL)
    clean = re.sub(r'%%.*$', '', clean, flags=re.MULTILINE)
    clean = clean.strip()

    for dtype, pattern in DIAGRAM_TYPES.items():
        if re.match(pattern, clean, re.MULTILINE):
            return dtype, True

    return 'unknown', False


def validate_syntax(content: str) -> dict:
    """Perform syntax validation without rendering."""
    errors = []
    warnings = []

    # Check for diagram type
    dtype, valid = detect_diagram_type(content)
    if not valid:
        errors.append("No valid diagram type declaration found on first line")

    # Check balanced brackets (excluding strings)
    bracket_pairs = {'[': ']', '(': ')', '{': '}'}
    stack = []
    in_string = False
    string_char = None

    for i, char in enumerate(content):
        # Handle string detection
        if char in ['"', "'"] and (i == 0 or content[i-1] != '\\'):
            if not in_string:
                in_string = True
                string_char = char
            elif char == string_char:
                in_string = False
                string_char = None
            continue

        if in_string:
            continue

        # Check brackets
        if char in bracket_pairs.keys():
            stack.append((char, i))
        elif char in bracket_pairs.values():
            if not stack:
                errors.append(f"Unmatched closing bracket '{char}' at position {i}")
            elif bracket_pairs.get(stack[-1][0]) != char:
                errors.append(f"Mismatched bracket at position {i}: expected '{bracket_pairs[stack[-1][0]]}' but found '{char}'")
            else:
                stack.pop()

    for bracket, pos in stack:
        errors.append(f"Unclosed bracket '{bracket}' at position {pos}")

    # Check for common issues
    lines = content.split('\n')
    for line_num, line in enumerate(lines, 1):
        stripped = line.strip()

        # Skip comments and empty lines
        if stripped.startswith('%%') or not stripped:
            continue

        # Check for arrow without target (flowcharts)
        if dtype in ['graph', 'flowchart']:
            if re.search(r'-->\s*$', stripped):
                errors.append(f"Line {line_num}: Arrow without target node")
            if re.search(r'^\s*-->', stripped):
                errors.append(f"Line {line_num}: Arrow without source node")

    # Check node ID validity (for flowcharts)
    if dtype in ['graph', 'flowchart']:
        # Find node definitions - match node IDs before brackets
        node_pattern = r'^\s*([A-Za-z_][A-Za-z0-9_]*)\s*[\[\(\{]'
        for line_num, line in enumerate(lines, 1):
            matches = re.findall(r'(?:^|\s)([^\s\[\(\{\-]+)\s*[\[\(\{]', line)
            for node in matches:
                # Skip keywords
                if node.lower() in ['subgraph', 'end', 'direction', 'style', 'class', 'click']:
                    continue
                if node.startswith('--') or node.startswith('..'):
                    continue
                # Check if node starts with number
                if re.match(r'^\d', node):
                    warnings.append(f"Line {line_num}: Node ID '{node}' starts with a number (may cause issues)")
                # Check for hyphens in node IDs
                if '-' in node and not node.startswith('-'):
                    warnings.append(f"Line {line_num}: Node ID '{node}' contains hyphen (use underscore instead)")

    # Check for sequence diagram issues
    if dtype == 'sequenceDiagram':
        for line_num, line in enumerate(lines, 1):
            stripped = line.strip()
            # Check for missing colon in messages
            if re.match(r'^[A-Za-z_]\w*\s*-+>+\s*[A-Za-z_]\w*\s*$', stripped):
                warnings.append(f"Line {line_num}: Message arrow without message text (add ': message')")

    return {
        'valid': len(errors) == 0,
        'diagram_type': dtype,
        'errors': errors,
        'warnings': warnings
    }


def validate_with_mmdc(content: str) -> dict:
    """Validate using mermaid-cli if available."""
    if not shutil.which('mmdc'):
        return {'checked': False, 'reason': 'mmdc not installed'}

    import tempfile
    with tempfile.NamedTemporaryFile(mode='w', suffix='.mmd', delete=False) as f:
        f.write(content)
        temp_path = f.name

    try:
        # Create a temp output path
        output_path = temp_path.replace('.mmd', '.png')

        result = subprocess.run(
            ['mmdc', '-i', temp_path, '-o', output_path, '-e', 'png'],
            capture_output=True,
            text=True,
            timeout=30
        )

        # Clean up output file if created
        Path(output_path).unlink(missing_ok=True)

        return {
            'checked': True,
            'valid': result.returncode == 0,
            'output': result.stderr if result.returncode != 0 else None
        }
    except subprocess.TimeoutExpired:
        return {'checked': True, 'valid': False, 'output': 'Validation timed out (>30s)'}
    except Exception as e:
        return {'checked': True, 'valid': False, 'output': str(e)}
    finally:
        Path(temp_path).unlink(missing_ok=True)


def print_result(result: dict, json_output: bool = False):
    """Print validation result."""
    if json_output:
        print(json.dumps(result, indent=2))
        return

    if result['valid']:
        print(f"✓ Valid {result['diagram_type']} diagram")
    else:
        print(f"✗ Invalid diagram (detected type: {result['diagram_type']})")
        print()
        print("Errors:")
        for error in result['errors']:
            print(f"  - {error}")

    if result['warnings']:
        print()
        print("Warnings:")
        for warning in result['warnings']:
            print(f"  - {warning}")

    if 'mmdc_validation' in result:
        mmdc = result['mmdc_validation']
        print()
        if not mmdc.get('checked'):
            print(f"Note: Full validation skipped ({mmdc.get('reason', 'unknown')})")
        elif mmdc.get('valid'):
            print("✓ Passed mermaid-cli rendering check")
        else:
            print("✗ Failed mermaid-cli rendering check")
            if mmdc.get('output'):
                print(f"  {mmdc['output']}")


def main():
    if len(sys.argv) < 2:
        print("Usage: mermaid_validate.py <file.mmd> [--stdin] [--full] [--json] [--check-deps]")
        print()
        print("Options:")
        print("  <file.mmd>   Path to Mermaid file to validate")
        print("  --stdin      Read Mermaid content from stdin")
        print("  --full       Also validate with mermaid-cli (if installed)")
        print("  --json       Output results as JSON")
        print("  --check-deps Check if dependencies are installed")
        sys.exit(1)

    if sys.argv[1] == '--check-deps':
        has_deps = check_dependencies()
        sys.exit(0 if has_deps else 1)

    # Parse arguments
    json_output = '--json' in sys.argv
    full_validation = '--full' in sys.argv
    use_stdin = '--stdin' in sys.argv

    # Get content
    if use_stdin:
        content = sys.stdin.read()
    else:
        filepath = Path(sys.argv[1])
        if not filepath.exists():
            error = {'error': f'File not found: {filepath}'}
            if json_output:
                print(json.dumps(error))
            else:
                print(f"Error: {error['error']}")
            sys.exit(1)
        content = filepath.read_text()

    # Validate
    result = validate_syntax(content)

    # Optional: validate with mmdc if installed
    if full_validation:
        mmdc_result = validate_with_mmdc(content)
        result['mmdc_validation'] = mmdc_result
        # If syntax is valid but mmdc fails, mark as invalid
        if result['valid'] and mmdc_result.get('checked') and not mmdc_result.get('valid'):
            result['valid'] = False
            result['errors'].append("Failed mermaid-cli rendering (see mmdc_validation)")

    print_result(result, json_output)
    sys.exit(0 if result['valid'] else 1)


if __name__ == '__main__':
    main()
