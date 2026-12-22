import { fromJson, type JsonValue } from '@bufbuild/protobuf';
import { createClient, type Client, type Transport } from '@connectrpc/connect';
import {
  AssetService,
  UploadAssetResponseSchema,
  type Asset
} from '../../proto/assets/v1/assets_pb';
import { Session } from '../authentication/session';
import { server_grpc_url } from '../config';

export function createAssetClient(transport: Transport): Client<typeof AssetService> {
  return createClient(AssetService, transport);
}

/** Where a screen, or an img element, loads an asset from. Asset URLs are relative to the server. */
export function assetSource(asset: Pick<Asset, 'url'>): string {
  return new URL(asset.url, server_grpc_url()).toString();
}

/**
 * Uploads a file as a new asset. This is a plain HTTP request rather than an RPC: files can be large,
 * and take longer than an RPC may.
 * @param sceneId The scene to upload to, empty for the shared assets
 * @param pack With an empty sceneId: the content pack to upload to the shared assets of
 * @param path The path of the new asset in that folder, e.g. maps/cave.webp
 */
export function uploadAsset(
  sceneId: string,
  pack: string,
  path: string,
  file: Blob
): Promise<Asset | undefined> {
  return postAsset({ scene_id: sceneId, pack, path }, file);
}

/** Uploads an image for the token of a character, allowed for its player and GMs. */
export function uploadCharacterImage(
  characterId: string,
  name: string,
  file: Blob
): Promise<Asset | undefined> {
  return postAsset({ character_id: characterId, path: name }, file);
}

async function postAsset(query: Record<string, string>, file: Blob): Promise<Asset | undefined> {
  const url = new URL('/api/assets/upload', server_grpc_url());
  url.search = new URLSearchParams(query).toString();

  const send = () => {
    const token = Session.accessToken();

    return fetch(url, {
      method: 'POST',
      headers: token ? { Authorization: token } : {},
      body: file
    });
  };

  await Session.ensureFresh();
  let response = await send();
  // The access token got rejected (expired / revoked), refresh once and retry
  if (response.status === 401 && Session.canRefresh() && (await Session.refresh())) {
    response = await send();
  }
  if (!response.ok) {
    throw new Error((await response.text()).trim() || response.statusText);
  }

  const body = (await response.json()) as JsonValue;

  return fromJson(UploadAssetResponseSchema, body).asset;
}
