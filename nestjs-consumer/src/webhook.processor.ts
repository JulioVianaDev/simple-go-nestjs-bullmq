import { Processor, WorkerHost } from '@nestjs/bullmq';
import { Logger } from '@nestjs/common';
import { Job } from 'bullmq';

@Processor('webhook', {
  connection: {
    host: 'localhost',
    port: 6379,
  },
})
export class WebhookProcessor extends WorkerHost {
  private readonly logger = new Logger(WebhookProcessor.name);

  async process(job: Job<any, any, string>): Promise<any> {
    this.logger.log(`📥 Processing job ${job.id} from webhook queue`);
    this.logger.log(`Job name: ${job.name}`);
    this.logger.log(`Job data: ${JSON.stringify(job.data, null, 2)}`);

    try {
      // Simulate some processing work
      await this.processWebhook(job.data);

      this.logger.log(`✅ Job ${job.id} completed successfully`);
      return { success: true, processedAt: new Date().toISOString() };
    } catch (error) {
      this.logger.error(`❌ Job ${job.id} failed: ${error.message}`);
      throw error;
    }
  }

  private async processWebhook(data: any): Promise<void> {
    // Simulate async work
    return new Promise((resolve) => {
      setTimeout(() => {
        this.logger.log(
          `Processing webhook event: ${data.data?.event || 'unknown'}`,
        );
        this.logger.log(`Message: ${data.message}`);
        resolve();
      }, 1000);
    });
  }
}
