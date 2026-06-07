/**
 * ドラッグ中のノード情報をグローバルに共有する Svelte writable store。
 *
 * 値: null | { nodeId: string, collectionId: string }
 *
 * TreeNode 間でドラッグ中ノードを把握するために使用する。
 * コンポーネント間で import して $dragState で参照できる。
 */
import { writable } from 'svelte/store';

export const dragState = writable(null);
