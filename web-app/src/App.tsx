import {createMemo, createSignal, For, Loading, refresh, Show,} from "solid-js";

import "./App.css";

import {IChannel} from "./interfaces";
import {jellyTvAPI} from "./lib/api/client";
import {ChannelCard} from "../components/cards/channelCard";
import {CreateChannelCard} from "../components/cards/createChannelCard";
import {ChannelForm} from "../components/form/channelForm";

export default function App() {
    const channels = createMemo(() => jellyTvAPI.getChannels())

    const [formOpen, setFormOpen] = createSignal(false);
    const [editingChannel, setEditingChannel] =
        createSignal<IChannel | undefined>(undefined);

    function onEdit(channel: IChannel) {
        setEditingChannel(channel);
        setFormOpen(true);
    }

    function onCreate() {
        setEditingChannel(undefined);
        setFormOpen(true);
    }

    function closeForm() {
        setFormOpen(false);
        setEditingChannel(undefined);
    }

    return (
        <main class="flex bg-[#282c34] min-h-screen text-white">
            <section class="channels-page">
                <h1 class={"text-4xl font-semibold my-4"}>JellyTV Bridge</h1>

                <div id={"header"} class="flex justify-between items-center gap-4 mb-6">
                    <div>
                        <h2 class={"text-2xl font-semibold mb-1"}>Channels</h2>
                        <span class={"text-[#a1a1ad]"}>Manage your live TV broadcasters</span>
                    </div>

                    <Loading fallback={<span>0 channel</span>}>
                        <span>{channels()?.length} channel</span>
                    </Loading>
                </div>

                <div class="channels-grid">
                    <Loading>
                        <For each={channels()} keyed={channel => channel.id}>
                            {(channel) => (
                                <ChannelCard
                                    channel={channel()}
                                    onEdit={onEdit}
                                />
                            )}
                        </For>
                        <CreateChannelCard onCreate={onCreate}/>
                    </Loading>
                </div>
            </section>

            <Show when={formOpen()}>
                <ChannelForm
                    channel={editingChannel()}
                    refetchChannels={() => refresh(channels)}
                    onClose={closeForm}
                />
            </Show>
        </main>
    );
}
