<template>
	<GenericModal
		id="sessionExportModal"
		:title="$t('sessions.monthlyExport.title')"
		@open="resetSelection"
		@close="active = false"
	>
		<div class="row g-3">
			<div class="col-7">
				<label for="session-export-month" class="form-label">{{
					$t("sessions.period.month")
				}}</label>
				<select id="session-export-month" v-model="month" class="form-select" required>
					<option v-for="(label, index) in months" :key="index" :value="index + 1">
						{{ label }}
					</option>
				</select>
			</div>
			<div class="col-5">
				<label for="session-export-year" class="form-label">{{
					$t("sessions.period.year")
				}}</label>
				<select id="session-export-year" v-model="year" class="form-select" required>
					<option v-for="option in years" :key="option" :value="option">
						{{ option }}
					</option>
				</select>
			</div>
			<div class="col-12">
				<label for="session-export-vehicle" class="form-label">{{
					$t("sessions.vehicle")
				}}</label>
				<select id="session-export-vehicle" v-model="vehicle" class="form-select">
					<option :value="null">{{ $t("sessions.filter.allVehicles") }}</option>
					<option v-for="name in vehicles" :key="name" :value="name">
						{{ name || $t("sessions.monthlyExport.unassignedVehicle") }}
					</option>
				</select>
			</div>
			<div class="col-12">
				<label for="session-export-loadpoint" class="form-label">{{
					$t("sessions.loadpoint")
				}}</label>
				<select id="session-export-loadpoint" v-model="loadpoint" class="form-select">
					<option :value="null">{{ $t("sessions.filter.allLoadpoints") }}</option>
					<option v-for="name in loadpoints" :key="name" :value="name">
						{{ name || $t("sessions.monthlyExport.unassignedLoadpoint") }}
					</option>
				</select>
			</div>
		</div>
		<p class="text-body-secondary my-3" role="status">
			{{ previewMessage }}
		</p>
		<div class="d-flex flex-wrap justify-content-end gap-2">
			<button type="button" class="btn btn-outline-secondary" data-bs-dismiss="modal">
				{{ $t("general.cancel") }}
			</button>
			<a
				v-if="downloadHref"
				:href="downloadHref"
				class="btn btn-primary"
				download
				@click="handleDownloadClick($event, downloadHref)"
			>
				{{ $t("sessions.monthlyExport.download") }}
			</a>
			<button v-else type="button" class="btn btn-primary" disabled>
				{{ $t("sessions.monthlyExport.download") }}
			</button>
		</div>
	</GenericModal>
</template>

<script lang="ts">
import { defineComponent, type PropType } from "vue";
import api from "@/api";
import GenericModal from "@/components/Helper/GenericModal.vue";
import formatter from "@/mixins/formatter";
import { handleDownloadClick } from "@/utils/native";
import { dateParts } from "@/utils/time";
import type { Session } from "./types";

interface Preview {
	query: string;
	count: number | null;
}

function savedNames(sessions: Session[], field: "vehicle" | "loadpoint"): string[] {
	return [...new Set(sessions.map((session) => session[field] ?? ""))].sort((a, b) =>
		a.localeCompare(b)
	);
}

function resolveFilter(filter: string, names: string[], missingLabel: string): string | null {
	if (!filter) return null;
	const matchesName = names.includes(filter);
	const matchesMissing = filter === missingLabel && names.includes("");
	if (matchesName && matchesMissing) return null;
	if (matchesName) return filter;
	return matchesMissing ? "" : null;
}

export default defineComponent({
	name: "SessionExportModal",
	components: { GenericModal },
	mixins: [formatter],
	props: {
		sessions: { type: Array as PropType<Session[]>, required: true },
		initialMonth: { type: Number, required: true },
		initialYear: { type: Number, required: true },
		vehicleFilter: { type: String, required: true },
		loadpointFilter: { type: String, required: true },
	},
	data() {
		return {
			active: false,
			month: this.initialMonth,
			year: this.initialYear,
			vehicle: null as string | null,
			loadpoint: null as string | null,
			preview: null as Preview | null,
		};
	},
	computed: {
		months(): string[] {
			return Array.from({ length: 12 }, (_, index) => this.fmtMonthByIndex(index, "long"));
		},
		years(): number[] {
			let latest = Math.max(this.initialYear, dateParts(new Date()).year);
			for (const { created } of this.sessions) {
				latest = Math.max(latest, dateParts(new Date(created)).year);
			}
			return Array.from({ length: latest - 2000 }, (_, index) => latest - index);
		},
		vehicles(): string[] {
			return savedNames(this.sessions, "vehicle");
		},
		loadpoints(): string[] {
			return savedNames(this.sessions, "loadpoint");
		},
		query(): string | null {
			if (!this.active) return null;
			const params = new URLSearchParams({
				year: String(this.year),
				month: String(this.month),
			});
			if (this.vehicle !== null) params.set("vehicle", this.vehicle);
			if (this.loadpoint !== null) params.set("loadpoint", this.loadpoint);
			return params.toString();
		},
		previewMessage(): string {
			if (!this.preview || this.preview.query !== this.query) {
				return this.$t("sessions.monthlyExport.loading");
			}
			const { count } = this.preview;
			if (count === null) return this.$t("sessions.monthlyExport.error");
			if (count === 0) return this.$t("sessions.monthlyExport.empty");
			return this.$t("sessions.monthlyExport.count", count);
		},
		downloadHref(): string | null {
			if (!this.query || this.preview?.query !== this.query || !this.preview.count)
				return null;
			const params = new URLSearchParams(this.query);
			params.set("format", "xlsx");
			params.set("lang", this.$i18n.locale);
			return `./api/sessions?${params}`;
		},
	},
	watch: {
		async query(
			query: string | null,
			_oldQuery: string | null,
			onCleanup: (fn: () => void) => void
		) {
			this.preview = null;
			if (!query) return;

			let expired = false;
			onCleanup(() => {
				expired = true;
			});
			try {
				const { data } = await api.get<Session[]>(`sessions?${query}`);
				if (!expired) this.preview = { query, count: data?.length ?? 0 };
			} catch {
				if (!expired) this.preview = { query, count: null };
			}
		},
	},
	methods: {
		handleDownloadClick,
		resetSelection() {
			this.month = this.initialMonth;
			this.year = this.initialYear;
			this.vehicle = resolveFilter(
				this.vehicleFilter,
				this.vehicles,
				this.$t("main.vehicle.unknown")
			);
			this.loadpoint = resolveFilter(
				this.loadpointFilter,
				this.loadpoints,
				this.$t("main.loadpoint.fallbackName")
			);
			this.active = true;
		},
	},
});
</script>
