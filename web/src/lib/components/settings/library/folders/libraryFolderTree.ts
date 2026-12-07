import type { LibraryFolderOption } from '$lib/settings/types';

export interface TreeNode {
	name: string;
	path: string;
	parentPath?: string;
	depth: number;
	expanded: boolean;
	loaded: boolean;
	loading: boolean;
	error: string;
	children: string[];
}

export function createNode(
	entry: LibraryFolderOption,
	parentPath: string | undefined,
	depth: number
): TreeNode {
	return {
		name: entry.name,
		path: entry.path,
		parentPath,
		depth,
		expanded: false,
		loaded: false,
		loading: false,
		error: '',
		children: []
	};
}

export function folderPathChain(path: string) {
	const chain = ['/'];
	let current = '';
	for (const part of path.split('/').filter(Boolean)) {
		current += `/${part}`;
		chain.push(current);
	}
	return chain;
}

export function flattenTree(
	treeNodes: Record<string, TreeNode>,
	rootPath: string,
	showHidden = true
) {
	const root = treeNodes[rootPath];
	if (!root) {
		return [];
	}

	const flattened: TreeNode[] = [];
	appendVisible(treeNodes, root, flattened, showHidden);
	return flattened;
}

function appendVisible(
	treeNodes: Record<string, TreeNode>,
	node: TreeNode,
	flattened: TreeNode[],
	showHidden: boolean
) {
	flattened.push(node);
	if (!node.expanded) {
		return;
	}
	for (const childPath of node.children) {
		const child = treeNodes[childPath];
		if (child && (showHidden || !child.name.startsWith('.'))) {
			appendVisible(treeNodes, child, flattened, showHidden);
		}
	}
}
